package channels_test

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	topicName   = regexp.MustCompile(`<a href="/topics/\d+/">([^<]*)</a>`)
	postLink    = regexp.MustCompile(`<a class="post-date" href="/posts/(\d+)/"`)
	currentPage = regexp.MustCompile(`aria-current="page">(\d+)</a>`)
)

// addTopic makes a topic with the given posts by the user «member». The ID of the first post is ten times the ID of the topic.
func addTopic(t *testing.T, pool *pgxpool.Pool, id, channelID int64, title string, posts int) {
	t.Helper()
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) VALUES ($1, $2, $3)", id, channelID, title)
	exec(t, pool, `INSERT INTO posts (id, topic_id, author_id, html, source, created_at)
		SELECT $1 * 10 + n, $1, (SELECT id FROM users WHERE username = 'member'), 'Текст ' || n, '', '2010-06-12 19:30+00'
		FROM generate_series(0, $2 - 1) n`, id, posts)
}

func TestTopicAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for id := range int64(4) {
		addTopic(t, pool, id+1, id+1, "Секрет "+strconv.FormatInt(id+1, 10), 2)
	}
	tests := []struct {
		name string
		b    apptest.Browser
		open []int
	}{
		{"guest", p.guest, []int{200, 404, 404, 404}},
		{"member", p.member, []int{200, 200, 404, 404}},
		{"insider", p.insider, []int{200, 200, 200, 404}},
		{"admin", p.admin, []int{200, 200, 200, 404}},
	}
	for _, tt := range tests {
		for i, want := range tt.open {
			id := strconv.Itoa(i + 1)
			for _, page := range []string{"/channels/" + id + "/", "/topics/" + id + "/", "/posts/" + id + "0/", "/posts/" + id + "1/"} {
				resp, body := tt.b.Get(page)
				expectStatus(t, tt.name+" "+page, resp, want)
				if strings.Contains(body, "Секрет "+id) != (want == http.StatusOK) {
					t.Errorf("%s %s: wrong title in the page", tt.name, page)
				}
			}
		}
	}
	for _, page := range []string{"/topics/99/", "/topics/x/", "/topics/99999999999999999999/", "/posts/99/", "/posts/x/", "/posts/"} {
		resp, _ := p.admin.Get(page)
		expectStatus(t, page, resp, http.StatusNotFound)
	}
	resp, _ := p.guest.Post("/topics/1/", "https://evil.example", nil)
	expectStatus(t, "POST from a guest", resp, http.StatusNotFound)

	exec(t, pool, "ALTER TABLE sessions RENAME TO broken")
	resp, _ = p.member.Get("/topics/1/")
	expectStatus(t, "no sessions", resp, http.StatusInternalServerError)
}

func TestTopicList(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 10, 1, "Старая", 1)
	addTopic(t, pool, 20, 1, "Новая &lt;b&gt;", 3)
	addTopic(t, pool, 30, 1, "Закреплённая", 2)
	addTopic(t, pool, 40, 2, "Чужая", 1)
	exec(t, pool, "UPDATE topics SET pinned = true, closed = true WHERE id = 30")
	exec(t, pool, "INSERT INTO posts (id, topic_id, guest_name, html, source, created_at) VALUES (900, 20, '', 'x', '', '2010-12-30 19:30+00')")
	exec(t, pool, "INSERT INTO posts (id, topic_id, author_id, html, source, created_at) VALUES (901, 10, 1, 'x', '', '2010-12-31 19:30+00')")
	exec(t, pool, "UPDATE posts SET excerpt = 'Соль & <b>спички</b>' WHERE id = 901")
	_, body := p.guest.Get("/channels/1/")
	expect(t, "order", texts(topicName, body), "Закреплённая, Старая, Новая &amp;lt;b&amp;gt;")
	for text, count := range map[string]int{"Закреплена.": 1, "Закрыта.": 1, "Гость": 2, "1 янв 2011": 1, "13 июн 2010": 1,
		"<b>owner</b>": 1, "<b>member</b>": 4, "<p>Соль &amp; &lt;b&gt;спички&lt;/b&gt;</p>": 1, `class="topic-reply"`: 3, `class="topic-channel"`: 0, `class="list-name"`: 0, "Пока нет ответов": 0,
		"тема создана в</span> 2010": 1, "Тем пока нет.": 0, "Страницы тем": 0} {
		if got := strings.Count(body, text); got != count {
			t.Errorf("%q: %d times, want %d", text, got, count)
		}
	}

	for id := range int64(24) {
		addTopic(t, pool, 100+id, 1, "Тема "+strconv.FormatInt(id, 10), 1)
	}
	exec(t, pool, "UPDATE posts SET created_at = '2011-02-01' WHERE topic_id >= 100")
	_, body = p.guest.Get("/channels/1/")
	names := strings.Split(texts(topicName, body), ", ")
	if len(names) != 25 || names[0] != "Закреплённая" || names[1] != "Тема 23" || !strings.Contains(body, `href="/channels/1/?page=2">Дальше</a>`) {
		t.Errorf("wrong first page: %q", names)
	}
	if got := strings.Count(body, `class="topic-reply"`); got != 1 {
		t.Errorf("%d topics have the mark of a reply, want 1", got)
	}
	if got := strings.Count(body, "Пока нет ответов"); got != 24 {
		t.Errorf("%d topics have no replies, want 24", got)
	}
	if !strings.Contains(body, `<b>Походы</b> <span class="list-count">· 27 тем</span>`) {
		t.Error("no name and count of topics above the list")
	}
	_, body = p.guest.Get("/channels/1/?page=2")
	expect(t, "second page", texts(topicName, body), "Старая, Новая &amp;lt;b&amp;gt;")
	expect(t, "open page", texts(currentPage, body), "2")
	if strings.Contains(body, "Дальше") {
		t.Error("the last page has a link to the next one")
	}
	for _, page := range []string{"/channels/1/?page=3", "/channels/1/?page=0", "/channels/1/?page=x", "/channels/2/?page=2"} {
		resp, _ := p.member.Get(page)
		expectStatus(t, page, resp, http.StatusNotFound)
	}
}

func TestTopicPages(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 100, 1, "Длинная", 42)
	addTopic(t, pool, 200, 1, "Короткая", 1)
	addTopic(t, pool, 300, 1, "Средняя", 3)
	exec(t, pool, "UPDATE posts SET html = '<b>Ведущий</b>' WHERE id = 1000")
	exec(t, pool, "UPDATE posts SET author_id = NULL, guest_name = '<i>Гоша</i>' WHERE id = 1041")

	pages := []struct {
		query, first, last string
		count              int
	}{{"", "1001", "1020", 20}, {"?page=1", "1001", "1020", 20}, {"?page=2", "1021", "1040", 20}, {"?page=3", "1041", "1041", 1}}
	for _, tt := range pages {
		_, body := p.guest.Get("/topics/100/" + tt.query)
		// The first link is the leader.
		links := strings.Split(texts(postLink, body), ", ")
		if len(links) != tt.count+1 || links[0] != "1000" || links[1] != tt.first || links[len(links)-1] != tt.last {
			t.Errorf("page %q has links to the posts %q", tt.query, links)
		}
		for _, text := range []string{`id="post-1000"`, "<b>Ведущий</b>", "<h1>Длинная</h1>", "41 комментарий", `href="/topics/100/?page=3#post-1041"`, "13 июн 2010, 01:30"} {
			if !strings.Contains(body, text) {
				t.Errorf("page %q: no %q", tt.query, text)
			}
		}
		if !strings.Contains(body, "/static/js/pages.js") {
			t.Errorf("page %q: no script", tt.query)
		}
		if strings.Contains(body, "Дальше") != (tt.last != "1041") {
			t.Errorf("page %q: wrong link to the next page", tt.query)
		}
	}
	_, body := p.guest.Get("/topics/100/?page=3")
	if !strings.Contains(body, "&lt;i&gt;Гоша&lt;/i&gt;") {
		t.Error("no name of the guest")
	}
	for _, page := range []string{"?page=4", "?page=0", "?page=-1", "?page=x", "?page=99999999999999999999"} {
		resp, _ := p.guest.Get("/topics/100/" + page)
		expectStatus(t, page, resp, http.StatusNotFound)
	}

	exec(t, pool, "UPDATE topics SET closed = true WHERE id = 200")
	_, body = p.guest.Get("/topics/200/")
	if !strings.Contains(body, "Комментариев пока нет.") || !strings.Contains(body, "Тема закрыта") || strings.Contains(body, "В конец") {
		t.Error("wrong page of a closed topic without comments")
	}
	resp, _ := p.guest.Get("/topics/200/?page=2")
	expectStatus(t, "second page without comments", resp, http.StatusNotFound)
	if _, body = p.guest.Get("/topics/300/"); !strings.Contains(body, "2 комментария") || strings.Contains(body, "Тема закрыта") {
		t.Error("wrong page of a short topic")
	}

	for id, want := range map[string]string{
		"1000": "/topics/100/#post-1000", "1001": "/topics/100/#post-1001", "1020": "/topics/100/#post-1020",
		"1021": "/topics/100/?page=2#post-1021", "1040": "/topics/100/?page=2#post-1040",
		"1041": "/topics/100/?page=3#post-1041", "2000": "/topics/200/#post-2000",
	} {
		resp, body := p.guest.Get("/posts/" + id + "/")
		expect(t, "post "+id, strings.TrimPrefix(resp.URL.String(), p.guest.URL), want)
		if !strings.Contains(body, `id="post-`+id+`"`) {
			t.Errorf("the page of the post %s does not have it", id)
		}
	}
}
