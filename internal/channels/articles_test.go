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
	if home, calendar := strings.Index(body, "Главная"), strings.Index(body, "Календарь"); !strings.Contains(body[home:calendar], `<a href="/articles/"`) {
		t.Error("the link in the menu is not between the home page and the calendar")
	}

	addTopic(t, pool, 500, 1, "Обсуждение", 1)
	addArticle(t, pool, 100, 1, "Старая", 1)
	addArticle(t, pool, 90, 1, "Новая &lt;b&gt;", 200)
	exec(t, pool, "UPDATE topics SET cover = 'cover.jpeg' WHERE id = 90")
	exec(t, pool, "INSERT INTO article_topics VALUES (90, 500)")
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) VALUES (600, 1, 'Не статья')")
	_, body = p.guest.Get("/articles/")
	expect(t, "order", texts(topicName, body), "Новая &amp;lt;b&amp;gt;, Старая")
	for text, count := range map[string]int{`src="/article-files/cover.jpeg"`: 1, "<img src=\"/article-files/": 1, "article-plain": 1, "Начало &lt;b&gt;": 1,
		"<span>member</span>": 2, "2 комментария": 2, "1 янв 2010": 0, "2 янв 2010": 1, `<p class="article-channel">Походы</p>`: 2,
		"2 статьи с 2010 года": 1, "Страницы статей": 0, "Дальше": 0, "/static/js/articles.js": 1, "It is not a module": 0} {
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

	exec(t, pool, "DELETE FROM posts WHERE topic_id = 100 AND id > 1000")
	if _, body = p.guest.Get("/articles/"); strings.Count(body, "комментари") != 0 {
		t.Error("a card shows zero comments")
	}

	for id := range int64(24) {
		addArticle(t, pool, 200+id, 1, "Номер "+strconv.FormatInt(id, 10), 10)
	}
	_, body = p.guest.Get("/articles/")
	names := strings.Split(texts(topicName, body), ", ")
	if len(names) != 24 || names[0] != "Номер 23" || names[23] != "Номер 0" || !strings.Contains(body, `href="/articles/?page=2">Дальше</a>`) || !strings.Contains(body, "/static/js/pages.js") {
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

var (
	articleTopic = regexp.MustCompile(`<a href="(/articles/[^"]*)"(?: aria-current="(true)")?>([^<]*?) ?(?:<small>(\d+)</small>)?</a>`)
	articleYear  = regexp.MustCompile(`<option value="(\d*)"( selected)?>`)
	articleTotal = regexp.MustCompile(`<p class="articles-total">([^<]*)</p>`)
)

// filters returns the marked topics in brackets and the years, for example «Все [Походы 2] | 2010 [2009]».
func filters(body string) string {
	var topics, years []string
	_, nav, _ := strings.Cut(body, `<nav aria-label="Темы статей">`)
	nav, _, _ = strings.Cut(nav, "</nav>")
	for _, match := range articleTopic.FindAllStringSubmatch(nav, -1) {
		name := strings.TrimSpace(match[3] + " " + match[4])
		if match[2] != "" {
			name = "[" + name + "]"
		}
		topics = append(topics, name)
	}
	for _, match := range articleYear.FindAllStringSubmatch(body, -1) {
		if match[2] != "" {
			match[1] = "[" + match[1] + "]"
		}
		if match[1] != "" {
			years = append(years, match[1])
		}
	}
	return strings.Join(topics, ", ") + " | " + strings.Join(years, " ")
}

// setYear moves an article. The time is one hour after the new year in the club, which is the old year in UTC.
func setYear(t *testing.T, pool *pgxpool.Pool, id int64, year int) {
	t.Helper()
	exec(t, pool, "UPDATE posts SET created_at = make_timestamptz($2 - 1, 12, 31, 20, 0, 0, 'UTC') WHERE id = $1 * 10", id, year)
}

func TestArticleFilterAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	exec(t, pool, "INSERT INTO channels (id, name, description, position, audience) VALUES (15, 'Вода', '', 5, 'all'), (16, 'Горы', '', 6, 'all')")
	id := int64(0)
	add := func(channel int64, years ...int) {
		for _, year := range years {
			id++
			addArticle(t, pool, id, channel, "Статья "+strconv.FormatInt(id, 10), 0)
			setYear(t, pool, id, year)
		}
	}
	add(1, 2010, 2011)
	add(2, 2008, 2009, 2010)
	add(3, 2007, 2006, 2012, 2012)
	add(4, 2001, 2002, 2003, 2004, 2005)
	add(15, 2011)
	add(16, 2011)
	for _, tt := range []struct {
		name                         string
		b                            apptest.Browser
		total, filters, other, years string
	}{
		{"guest", p.guest, "4 статьи с 2010 года", "[Все], Походы 2, Вода 1, Горы 1 | 2011 2010", "", "Статья 16, Статья 15, Статья 2"},
		{"member", p.member, "7 статей с 2008 года", "[Все], Склад 3, Походы 2, Вода 1, Другое 1 | 2011 2010 2009 2008", "Статья 16", "Статья 16, Статья 15, Статья 2"},
		{"insider", p.insider, "11 статей с 2006 года", "[Все], Тайна 4, Склад 3, Походы 2, Другое 2 | 2012 2011 2010 2009 2008 2007 2006", "Статья 16, Статья 15", "Статья 16, Статья 15, Статья 2"},
		{"admin", p.admin, "11 статей с 2006 года", "[Все], Тайна 4, Склад 3, Походы 2, Другое 2 | 2012 2011 2010 2009 2008 2007 2006", "Статья 16, Статья 15", "Статья 16, Статья 15, Статья 2"},
	} {
		_, body := tt.b.Get("/articles/")
		expect(t, tt.name+" total", texts(articleTotal, body), tt.total)
		expect(t, tt.name+" filters", filters(body), tt.filters)
		_, body = tt.b.Get("/articles/?channel=other")
		expect(t, tt.name+" other", texts(topicName, body), tt.other)
		_, body = tt.b.Get("/articles/?year=2011")
		expect(t, tt.name+" year", texts(topicName, body), tt.years)
		expect(t, tt.name+" total with a filter", texts(articleTotal, body), tt.total)
	}

	// The closed channel 3 and the hidden channel 4 are the same as the channel 99, which does not exist.
	for _, query := range []string{"", "&year=2012", "&page=2"} {
		wantResp, want := p.guest.Get("/articles/?channel=99" + query)
		for _, channel := range []string{"2", "3", "4"} {
			resp, body := p.guest.Get("/articles/?channel=" + channel + query)
			expectStatus(t, channel+query, resp, wantResp.StatusCode)
			replacer := strings.NewReplacer("channel="+channel, "channel=99", `name="channel" value="`+channel+`"`, `name="channel" value="99"`)
			expect(t, "page of the closed channel "+channel+query, replacer.Replace(body), want)
		}
	}
}

func TestArticleFilters(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	resp, body := p.guest.Get("/articles/?year=2010&channel=other")
	expectStatus(t, "filter without articles", resp, http.StatusOK)
	if !strings.Contains(body, "Статей пока нет.") || strings.Contains(body, "article-filters") || strings.Contains(body, "articles-total") {
		t.Error("a site without articles has filters")
	}

	exec(t, pool, "UPDATE channels SET audience = 'all', group_id = NULL, hidden_at = NULL")
	exec(t, pool, "INSERT INTO channels (id, name, description, position, audience) VALUES (15, 'Вода', '', 5, 'all')")
	for id := range int64(26) {
		addArticle(t, pool, 100+id, 1, "Поход "+strconv.FormatInt(id, 10), 0)
		setYear(t, pool, 100+id, 2010)
	}
	for i, channel := range []int64{1, 2, 3, 4, 15} {
		addArticle(t, pool, 200+int64(i), channel, "Новая "+strconv.FormatInt(channel, 10), 0)
		setYear(t, pool, 200+int64(i), 2013)
	}
	const topics = "Походы 27, Склад 1, Тайна 1, Другое 2 | "
	for _, tt := range []struct{ query, found, filters string }{
		{"channel=2", "Новая 2", "Все, Походы 27, [Склад 1], Тайна 1, Другое 2 | 2013 2010"},
		{"channel=2&year=", "Новая 2", "Все, Походы 27, [Склад 1], Тайна 1, Другое 2 | 2013 2010"},
		{"channel=other", "Новая 15, Новая 4", "Все, Походы 27, Склад 1, Тайна 1, [Другое 2] | 2013 2010"},
		{"channel=15", "Новая 15", "Все, " + topics + "2013 2010"},
		{"year=2013&channel=", "Новая 15, Новая 4, Новая 3, Новая 2, Новая 1", "[Все], " + topics + "[2013] 2010"},
		{"channel=1&year=2013", "Новая 1", "Все, [Походы 27], Склад 1, Тайна 1, Другое 2 | [2013] 2010"},
		{"channel=1&year=2010&page=2", "Поход 1, Поход 0", "Все, [Походы 27], Склад 1, Тайна 1, Другое 2 | 2013 [2010]"},
		{"channel=other&year=2013", "Новая 15, Новая 4", "Все, Походы 27, Склад 1, Тайна 1, [Другое 2] | [2013] 2010"},
		{"channel=2&year=2010", "", "Все, Походы 27, [Склад 1], Тайна 1, Другое 2 | 2013 [2010]"},
		{"year=2011", "", "[Все], " + topics + "2013 [2011] 2010"},
		{"year=0000", "", "[Все], " + topics + "2013 2010 [0000]"},
		{"channel=99999999999999999999", "", "Все, " + topics + "2013 2010"},
	} {
		resp, body := p.guest.Get("/articles/?" + tt.query)
		expectStatus(t, tt.query, resp, http.StatusOK)
		expect(t, tt.query, texts(topicName, body), tt.found)
		expect(t, tt.query+" filters", filters(body), tt.filters)
		isEmpty := strings.Contains(body, "Таких статей нет.") && strings.Contains(body, `href="/articles/">Показать все</a>`)
		if isEmpty != (tt.found == "") {
			t.Errorf("%s: wrong message", tt.query)
		}
	}
	for _, query := range []string{"channel=0", "channel=-1", "channel=x", "channel=Other", "channel=1.5", "channel=-99999999999999999999", "channel=99999999999999999999x", "channel=2;", "year=2013;", "year=%zz", "page=1;", "year=13", "year=02013", "year=201x",
		"year=-201", "year=2013%0A", "page=0", "page=x", "page=3", "channel=2&page=2", "year=2011&page=2", "channel=1&year=2010&page=3"} {
		resp, _ := p.guest.Get("/articles/?" + query)
		expectStatus(t, query, resp, http.StatusNotFound)
	}

	_, body = p.guest.Get("/articles/?channel=1&year=2010&page=2")
	for _, want := range []string{`href="/articles/?year=2010"`, `href="/articles/?channel=2&amp;year=2010"`, `href="/articles/?channel=other&amp;year=2010"`,
		`<input type="hidden" name="channel" value="1">`, `href="/articles/?channel=1&amp;year=2010">1</a>`, `href="/articles/?channel=1&amp;year=2010&amp;page=2" aria-current="page">2</a>`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s", want)
		}
	}
	for query, want := range map[string]string{"": "Статьи|31", "?channel=1": "Походы|27", "?year=2010": "Статьи за 2010|26", "?channel=1&year=2010": "Походы за 2010|26"} {
		_, body := p.guest.Get("/articles/" + query)
		name, count, _ := strings.Cut(want, "|")
		if !strings.Contains(body, "<b>"+name+`</b> <span class="list-count">`+count+"</span>") {
			t.Errorf("%q: no %q above the list", query, want)
		}
	}
	_, body = p.guest.Get("/articles/?year=2010")
	if !strings.Contains(body, `href="/articles/?year=2010&amp;page=2">Дальше</a>`) || strings.Contains(body, `type="hidden"`) {
		t.Error("wrong link to the next page or a hidden field without a topic")
	}
}

func TestArticleOfDayBlock(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for id := range int64(25) {
		addArticle(t, pool, 100+id, 1, "Номер "+strconv.FormatInt(id, 10), int(id))
	}
	exec(t, pool, "UPDATE topics SET cover = 'small.jpeg' WHERE id = 100")
	const block = "Из архива"
	if _, body := p.guest.Get("/articles/"); strings.Contains(body, block) {
		t.Error("the block is there without candidates")
	}

	// Closed candidates must not come to the block, whatever the day is.
	exec(t, pool, "UPDATE topics SET cover_large = 'large.jpeg' WHERE id = 100")
	for i, channel := range []int64{2, 3, 4} {
		addArticle(t, pool, 200+int64(i), channel, "Секрет", 0)
		exec(t, pool, "UPDATE topics SET cover_large = 'secret.jpeg' WHERE id = $1", 200+i)
	}
	for _, query := range []string{"", "?page=1", "?channel=&year="} {
		_, body := p.guest.Get("/articles/" + query)
		lead, list, _ := strings.Cut(body, `class="list-head `)
		_, lead, found := strings.Cut(lead, block)
		if !found || texts(topicName, lead) != "Номер 0" || !strings.Contains(body, `src="/article-files/large.jpeg"`) ||
			!strings.Contains(lead, "Начало &lt;b&gt;") || !strings.Contains(lead, "2 комментария") || !strings.Contains(lead, "Походы") {
			t.Errorf("%q: wrong block: %s", query, lead)
		}
		if strings.Contains(body, "secret.jpeg") || strings.Contains(body, "Секрет") {
			t.Errorf("%q: a guest sees a closed article", query)
		}
		if got := len(topicName.FindAllString(list, -1)); got != 24 {
			t.Errorf("%q: %d articles in the list, want 24", query, got)
		}
	}
	_, body := p.guest.Get("/articles/?page=2")
	expect(t, "the article of the day in the list", texts(topicName, body), "Номер 0")
	for _, query := range []string{"?page=2", "?channel=1", "?year=2010", "?channel=other", "?channel=1&year=2010"} {
		if _, body := p.guest.Get("/articles/" + query); strings.Contains(body, block) || strings.Contains(body, "large.jpeg") {
			t.Errorf("%s: the block is there", query)
		}
	}
	exec(t, pool, "UPDATE channels SET hidden_at = now() WHERE id = 1")
	if _, body := p.guest.Get("/articles/"); strings.Contains(body, block) {
		t.Error("a guest without articles sees the block")
	}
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
