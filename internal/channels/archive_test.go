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

var archiveLink = regexp.MustCompile(`(?s)<p class="archive-link"><a href="([^"]*)">.*?(В архиве: [^<]*?)</a>`)

func archive(t *testing.T, pool *pgxpool.Pool, condition string) {
	t.Helper()
	exec(t, pool, "UPDATE topics SET archived_at = now() WHERE "+condition)
}

func deleteTopics(t *testing.T, pool *pgxpool.Pool, condition string) {
	t.Helper()
	exec(t, pool, "UPDATE topics SET deleted_at = now(), deleted_by = 1 WHERE "+condition)
}

func TestVisibility(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for i, name := range []string{"Обычная", "Архивная", "Удалённая", "Удалённая из архива"} {
		id := int64(i + 1)
		addTopic(t, pool, id, 1, name, 1)
		addArticle(t, pool, id+10, 1, "Статья: "+name, i)
		exec(t, pool, "UPDATE topics SET cover_large = 'large.jpeg' WHERE id = $1", id+10)
		exec(t, pool, "UPDATE topics SET phpbb_id = id WHERE id = $1", id)
		exec(t, pool, "UPDATE posts SET source = NULL, phpbb_id = id WHERE topic_id = $1", id)
	}
	exec(t, pool, "INSERT INTO article_topics SELECT a, f FROM generate_series(11, 14) a, generate_series(1, 4) f")
	archive(t, pool, "id IN (2, 4, 12, 14)")
	deleteTopics(t, pool, "id IN (3, 4, 13, 14)")

	for name, b := range map[string]apptest.Browser{"guest": p.guest, "member": p.member, "admin": p.admin} {
		for _, tt := range []struct{ address, topics string }{
			{"/channels/1/", "Статья: Обычная, Обычная"},
			{"/topics/", "Статья: Обычная, Обычная"},
			{"/topics/?filter=unanswered", "Обычная"},
			{"/channels/1/archive/", "Статья: Архивная, Архивная"},
			{"/topics/archive/", "Статья: Архивная, Архивная"},
		} {
			_, body := b.Get(tt.address)
			expect(t, name+" "+tt.address, texts(topicName, body), tt.topics)
			if tt.address == "/topics/" {
				expect(t, name+" tabs", texts(tabCount, body), "Все темы 2, Без ответов 1")
			}
			if strings.Contains(tt.address, "archive") == strings.Contains(body, "В архиве: 2 темы") {
				t.Errorf("%s %s: wrong link to the archive", name, tt.address)
			}
			if name == "guest" {
				expect(t, "menu of "+tt.address, texts(menuTopics, body), "Походы 2")
			}
		}

		_, body := b.Get("/articles/")
		lead, list, _ := strings.Cut(body, `class="article-cards"`)
		expect(t, name+" articles", texts(topicName, list), "Статья: Архивная, Статья: Обычная")
		if strings.Contains(lead, "Удалённая") || !strings.Contains(lead, `class="article-lead`) || !strings.Contains(lead, "2 статьи") {
			t.Errorf("%s: wrong article of the day or count", name)
		}
		expect(t, name+" filters", filters(body), "[Все], Походы 2 | 2010")
		_, body = b.Get("/topics/11/")
		expect(t, name+" topics of an article", texts(connectedName, body), "Обычная, Архивная")
		_, body = b.Get("/topics/1/")
		expect(t, name+" articles of a topic", texts(connectedName, body), "Статья: Обычная, Статья: Архивная")

		for id := range 4 {
			topic := strconv.Itoa(id + 1)
			want := http.StatusOK
			if id >= 2 && name != "admin" {
				want = http.StatusNotFound
			}
			for _, page := range []string{"/topics/" + topic + "/", "/posts/" + topic + "0/", "/forum/viewtopic.php?t=" + topic,
				"/forum/viewtopic.php?p=" + topic + "0", "/forum/viewtopic.php?t=" + topic + "&start=0"} {
				resp, body := b.Get(page)
				expectStatus(t, name+" "+page, resp, want)
				if (want == http.StatusNotFound) == strings.Contains(body, "Текст 0") {
					t.Errorf("%s %s: wrong text", name, page)
				}
			}
		}
	}
}

func TestArchiveAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for id := range int64(4) {
		n := strconv.FormatInt(id+1, 10)
		addTopic(t, pool, id+1, id+1, "Секрет "+n, 1)
		addTopic(t, pool, id+11, id+1, "Открытая "+n, 1)
	}
	archive(t, pool, "id < 10")
	for _, tt := range []struct {
		name         string
		b            apptest.Browser
		topics, link string
		open         []int
	}{
		{"guest", p.guest, "Секрет 1", "В архиве: 1 тема", []int{200, 404, 404, 404}},
		{"member", p.member, "Секрет 2, Секрет 1", "В архиве: 2 темы", []int{200, 200, 404, 404}},
		{"insider", p.insider, "Секрет 3, Секрет 2, Секрет 1", "В архиве: 3 темы", []int{200, 200, 200, 404}},
		{"admin", p.admin, "Секрет 3, Секрет 2, Секрет 1", "В архиве: 3 темы", []int{200, 200, 200, 404}},
	} {
		_, body := tt.b.Get("/topics/archive/")
		expect(t, tt.name+" archive", texts(topicName, body), tt.topics)
		_, body = tt.b.Get("/topics/")
		expect(t, tt.name+" link", texts(archiveLink, body), "/topics/archive/ "+tt.link)
		for i, want := range tt.open {
			n := strconv.Itoa(i + 1)
			resp, body := tt.b.Get("/channels/" + n + "/archive/")
			expectStatus(t, tt.name+" archive "+n, resp, want)
			if want == http.StatusOK {
				expect(t, tt.name+" archive "+n, texts(topicName, body), "Секрет "+n)
			} else if strings.Contains(body, "Секрет") {
				t.Errorf("%s sees the archive %s", tt.name, n)
			}
		}
	}
}

func TestArchivePages(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for _, page := range []string{"/channels/1/archive/", "/topics/archive/"} {
		resp, body := p.guest.Get(page)
		expectStatus(t, page, resp, http.StatusOK)
		if !strings.Contains(body, "В архиве пока пусто.") || !strings.Contains(body, "Старые темы, которые мы убрали") || !strings.Contains(body, "<h1>Архив</h1>") {
			t.Errorf("%s: wrong empty archive", page)
		}
	}
	for id := range int64(27) {
		addTopic(t, pool, id+1, 1, "Тема "+strconv.FormatInt(id+1, 10), 1)
	}
	for _, page := range []string{"/channels/1/", "/topics/"} {
		if _, body := p.guest.Get(page + "?page=2"); strings.Contains(body, "В архиве") {
			t.Errorf("%s: a link to an empty archive", page)
		}
	}
	// The pinned topic is the oldest one.
	exec(t, pool, "UPDATE topics SET pinned = true, closed = true WHERE id = 1")
	archive(t, pool, "true")
	for _, page := range []string{"/channels/1/", "/topics/"} {
		_, body := p.guest.Get(page)
		if !strings.Contains(body, "Тем пока нет.") {
			t.Errorf("%s: no message", page)
		}
		expect(t, page+" link", texts(archiveLink, body), page+"archive/ В архиве: 27 тем")
		_, body = p.guest.Get(page + "archive/")
		names := strings.Split(texts(topicName, body), ", ")
		if len(names) != 25 || names[0] != "Тема 27" || !strings.Contains(body, `href="`+page+`archive/?page=2">Дальше`) || !strings.Contains(body, `class="back" href="`+page+`"`) {
			t.Errorf("%s: wrong first page %q", page, names)
		}
		_, body = p.guest.Get(page + "archive/?page=2")
		expect(t, page+" second page", texts(topicName, body), "Тема 2, Тема 1")
		if strings.Contains(body, "Закреплена.") {
			t.Errorf("%s: an archived topic has a pin", page)
		}
		for _, query := range []string{"?page=3", "?page=0", "?page=x"} {
			resp, _ := p.guest.Get(page + "archive/" + query)
			expectStatus(t, page+query, resp, http.StatusNotFound)
		}
	}
	exec(t, pool, "UPDATE topics SET archived_at = NULL WHERE id <= 26")
	_, body := p.guest.Get("/channels/1/?page=2")
	expect(t, "link on the second page", texts(archiveLink, body), "/channels/1/archive/ В архиве: 1 тема")
	_, body = p.guest.Get("/channels/1/")
	if !strings.HasPrefix(texts(topicName, body), "Тема 1, ") || !strings.Contains(body, "Закреплена.") {
		t.Error("the topic is not pinned after the return from the archive")
	}
}

func TestNotes(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 2)
	exec(t, pool, "INSERT INTO topic_visits SELECT id, 1, 10 FROM users")
	const (
		closed   = "Тема закрыта"
		archived = "Тема в архиве. Её можно читать, но новые комментарии закрыты."
		deleted  = "Тема удалена. Её видят только администраторы."
	)
	for _, tt := range []struct{ name, set, note string }{
		{"usual", "closed = false", ""},
		{"closed", "closed = true", closed},
		{"archived", "closed = false, archived_at = now()", archived},
		{"deleted from the archive", "deleted_at = now(), deleted_by = 1", deleted},
		{"deleted", "archived_at = NULL", deleted},
		{"closed and deleted", "closed = true", deleted},
	} {
		exec(t, pool, "UPDATE topics SET "+tt.set)
		_, body := p.admin.Get("/topics/1/")
		for _, note := range []string{closed, archived, deleted} {
			if strings.Contains(body, note) != (note == tt.note) {
				t.Errorf("%s: wrong note %q", tt.name, note)
			}
		}
		for _, text := range []string{`class="respond"`, `id="comment-field"`} {
			if strings.Contains(body, text) != (tt.note == "") {
				t.Errorf("%s: wrong %s", tt.name, text)
			}
		}
		expect(t, tt.name+": new comments", texts(newList, body), "11:11:1")
	}
}

func TestCommentAfterAction(t *testing.T) {
	t.Parallel()
	pool, address, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	member := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "text": "Текст"}
	admin := fields(member, "user", userID(t, pool, "owner"), "key", "key-11111111")
	first, _ := p.member.Send("/topics/1/comments", member)
	expectStatus(t, "first comment", first, http.StatusCreated)

	for _, tt := range []struct {
		name, set, text           string
		memberStatus, adminStatus int
	}{
		{"archived", "archived_at = now()", "Тема в архиве", 409, 409},
		{"deleted from the archive", "deleted_at = now(), deleted_by = 1", "Тема удалена", 404, 409},
		{"deleted", "archived_at = NULL", "Тема удалена", 404, 409},
	} {
		exec(t, pool, "UPDATE topics SET "+tt.set)
		resp, _ := p.member.Send("/topics/1/comments", fields(member, "key", "key-22222222"))
		expectStatus(t, tt.name+": member", resp, tt.memberStatus)
		resp, body := p.admin.Send("/topics/1/comments", admin)
		expectStatus(t, tt.name+": admin", resp, tt.adminStatus)
		if !strings.Contains(body, tt.text) {
			t.Errorf("%s: message %q", tt.name, body)
		}
		resp, _ = p.member.Send("/topics/1/comments", member)
		expectStatus(t, tt.name+": repeated", resp, http.StatusCreated)
		expect(t, tt.name+": repeated", resp.Header.Get("Location"), first.Header.Get("Location"))
		seen, _ := p.admin.Post("/topics/1/seen", address, map[string][]string{"user": {admin["user"]}, "ids": {"10"}})
		expectStatus(t, tt.name+": marks", seen, http.StatusNoContent)
	}
	expect(t, "comments", value(t, pool, "SELECT count(*)::text FROM posts"), "2")
}

func TestUsedKeyInDeletedTopic(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	addTopic(t, pool, 2, 1, "Другая тема", 1)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "text": "Текст"}
	resp, _ := p.member.Send("/topics/1/comments", form)
	expectStatus(t, "first comment", resp, http.StatusCreated)
	resp, _ = p.member.Send("/topics/2/comments", form)
	expectStatus(t, "different topic", resp, http.StatusUnprocessableEntity)
	deleteTopics(t, pool, "id = 2")
	resp, _ = p.member.Send("/topics/2/comments", form)
	expectStatus(t, "deleted topic", resp, http.StatusNotFound)
}

func TestCommentDuringAction(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "text": "Текст"}
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), "UPDATE topics SET archived_at = now() WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	status := make(chan int)
	go func() {
		resp, _ := p.member.Send("/topics/1/comments", form)
		status <- resp.StatusCode
	}()
	for isWaiting := false; !isWaiting; {
		// The transaction itself would always get the same list of activities.
		if err := pool.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM pg_stat_activity WHERE $1 = ANY(pg_blocking_pids(pid)))", tx.Conn().PgConn().PID()).Scan(&isWaiting); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := <-status; got != http.StatusConflict {
		t.Errorf("status %d", got)
	}
}
