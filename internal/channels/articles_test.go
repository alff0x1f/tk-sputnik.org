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

var connectedName = regexp.MustCompile(`(?:<li>|(?:Статья|Связанная тема): )<a href="/topics/\d+/">([^<]*)</a>`)

// addArticle makes an article of the given day of 2010 with two comments of the next year.
func addArticle(t *testing.T, pool *pgxpool.Pool, id, channelID int64, title string, day int) {
	t.Helper()
	addTopic(t, pool, id, channelID, title, 3)
	exec(t, pool, "UPDATE topics SET kind = 'article' WHERE id = $1", id)
	exec(t, pool, "UPDATE posts SET created_at = timestamptz '2009-12-31 19:30+00' + $2 * interval '1 day', excerpt = 'Начало <b>' WHERE id = $1 * 10", id, day)
	exec(t, pool, "UPDATE posts SET created_at = '2011-05-01 10:00+00' WHERE topic_id = $1 AND id > $1 * 10", id)
}

func TestArticleAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for id := range int64(4) {
		n := strconv.FormatInt(id+1, 10)
		addArticle(t, pool, id+1, id+1, "Статья "+n, int(id))
		addTopic(t, pool, id+11, id+1, "Форум "+n, 1)
	}
	// Each article has the forum topics of all channels, and each forum topic has all articles.
	exec(t, pool, "INSERT INTO article_topics SELECT a, f FROM generate_series(1, 4) a, generate_series(11, 14) f")
	for _, tt := range []struct {
		name                  string
		b                     apptest.Browser
		list, forum, articles string
	}{
		{"guest", p.guest, "Статья 1", "Форум 1", "Статья 1"},
		{"member", p.member, "Статья 2, Статья 1", "Форум 1, Форум 2", "Статья 1, Статья 2"},
		{"insider", p.insider, "Статья 3, Статья 2, Статья 1", "Форум 1, Форум 2, Форум 3", "Статья 1, Статья 2, Статья 3"},
		{"admin", p.admin, "Статья 3, Статья 2, Статья 1", "Форум 1, Форум 2, Форум 3", "Статья 1, Статья 2, Статья 3"},
	} {
		_, body := tt.b.Get("/articles/")
		expect(t, tt.name+" articles", texts(topicName, body), tt.list)
		_, body = tt.b.Get("/topics/1/")
		expect(t, tt.name+" forum topics of the article", texts(connectedName, body), tt.forum)
		_, body = tt.b.Get("/topics/11/")
		expect(t, tt.name+" articles of the forum topic", texts(connectedName, body), tt.articles)
		if strings.Contains(body, "Обсуждения на форуме") {
			t.Errorf("%s: a forum topic has the block of an article", tt.name)
		}
	}

	exec(t, pool, "DELETE FROM article_topics WHERE topic_id = 11 OR article_id = 1")
	exec(t, pool, "INSERT INTO article_topics VALUES (1, 12)")
	for _, page := range []string{"/topics/1/", "/topics/11/"} {
		if _, body := p.guest.Get(page); strings.Contains(body, "Обсуждения на форуме") || strings.Contains(body, `class="connected"`) {
			t.Errorf("%s: a guest sees a sign of a closed topic", page)
		}
	}
}

func TestArticles(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	resp, body := p.guest.Get("/articles/")
	expectStatus(t, "empty list", resp, http.StatusOK)
	if !strings.Contains(body, "Статей пока нет.") || !strings.Contains(body, `<a href="/articles/" aria-current="page">`) {
		t.Error("wrong empty list")
	}

	addTopic(t, pool, 500, 1, "Обсуждение", 1)
	addArticle(t, pool, 100, 1, "Старая", 1)
	addArticle(t, pool, 90, 1, "Новая &lt;b&gt;", 200)
	exec(t, pool, "UPDATE topics SET cover = 'cover.jpeg' WHERE id = 90")
	exec(t, pool, "INSERT INTO article_topics VALUES (90, 500)")
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) VALUES (600, 1, 'Не статья')")
	_, body = p.guest.Get("/articles/")
	expect(t, "order", texts(topicName, body), "Новая &amp;lt;b&amp;gt;, Старая")
	for text, count := range map[string]int{`src="/article-files/cover.jpeg"`: 1, "article-cover": 1, "Начало &lt;b&gt;": 2, "<b>member</b>": 2, "2 комментария": 2,
		"1 янв 2010": 0, "2 янв 2010": 1, `<a href="/channels/1/">Походы</a>`: 2, "Страницы статей": 0, "Дальше": 0} {
		if got := strings.Count(body, text); got != count {
			t.Errorf("%q: %d times, want %d", text, got, count)
		}
	}
	if _, body = p.guest.Get("/topics/90/"); !strings.Contains(body, "Обсуждения на форуме") || texts(connectedName, body) != "Обсуждение" {
		t.Error("no forum topic below the article")
	}
	if _, body = p.guest.Get("/topics/500/"); !strings.Contains(body, `Статья: <a href="/topics/90/">`) {
		t.Error("no article below the forum topic")
	}
	exec(t, pool, "UPDATE topics SET kind = 'discussion' WHERE id = 90")
	if _, body = p.guest.Get("/topics/500/"); !strings.Contains(body, `Связанная тема: <a href="/topics/90/">`) {
		t.Error("wrong name of a discussion")
	}

	for id := range int64(25) {
		addArticle(t, pool, 200+id, 1, "Номер "+strconv.FormatInt(id, 10), 10)
	}
	_, body = p.guest.Get("/articles/")
	names := strings.Split(texts(topicName, body), ", ")
	if len(names) != 25 || names[0] != "Номер 24" || names[24] != "Номер 0" || !strings.Contains(body, `href="/articles/?page=2">Дальше</a>`) || !strings.Contains(body, "/static/js/pages.js") {
		t.Errorf("wrong first page: %q", names)
	}
	_, body = p.guest.Get("/articles/?page=2")
	expect(t, "second page", texts(topicName, body), "Старая")
	expect(t, "open page", texts(currentPage, body), "2")
	for _, page := range []string{"?page=3", "?page=0", "?page=x"} {
		resp, _ := p.guest.Get("/articles/" + page)
		expectStatus(t, page, resp, http.StatusNotFound)
	}
	resp, _ = p.guest.Post("/articles/", p.guest.URL, nil)
	expectStatus(t, "POST from a guest", resp, http.StatusNotFound)
}

func TestTopicOrder(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 10, 1, "Недавняя", 2)
	addTopic(t, pool, 20, 1, "Равная", 2)
	addTopic(t, pool, 30, 1, "Закреплённая", 1)
	exec(t, pool, "UPDATE topics SET pinned = true WHERE id = 30")
	exec(t, pool, "UPDATE posts SET created_at = '2008-01-01' WHERE topic_id = 30")
	addTopic(t, pool, 900, 1, "Старая статья", 1)
	exec(t, pool, "UPDATE topics SET kind = 'article' WHERE id = 900")
	exec(t, pool, "UPDATE posts SET created_at = '2007-09-01' WHERE topic_id = 900")
	_, body := p.guest.Get("/channels/1/")
	expect(t, "order", texts(topicName, body), "Закреплённая, Равная, Недавняя, Старая статья")
	if got := strings.Count(body, `class="topic-kind">Статья</span>`); got != 1 {
		t.Errorf("%d topics have the mark of an article, want 1", got)
	}
}
