package channels_test

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	sortLink   = regexp.MustCompile(`<a class="button sort-button" href="([^"]*)">`)
	sortName   = regexp.MustCompile(`<label for="pick-\d+">([^<]*)</label>`)
	sortYear   = regexp.MustCompile(`<option value="\d+"(?: (selected))?>(\d+) и раньше · (\d+)</option>`)
	sortChoice = regexp.MustCompile(`<option value="\w*" selected>([^<]*)</option>`)
)

const noSuchTopics = "Нет тем с такими условиями."

func TestSortingAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	lists := []string{"/channels/1/", "/topics/", "/channels/1/archive/", "/topics/archive/"}
	for _, list := range lists {
		if _, body := p.admin.Get(list); strings.Contains(body, "Разобрать") {
			t.Errorf("%s: an empty list has the button", list)
		}
		resp, body := p.admin.Get(list + "?mode=sort")
		expectStatus(t, "empty "+list, resp, http.StatusOK)
		if !strings.Contains(body, noSuchTopics) {
			t.Errorf("%s: no message in the empty mode", list)
		}
	}

	addTopic(t, pool, 1, 1, "Обычная", 1)
	addTopic(t, pool, 2, 1, "Архивная", 1)
	addTopic(t, pool, 3, 2, "Со склада", 2)
	addTopic(t, pool, 4, 2, "Архив склада", 2)
	addTopic(t, pool, 5, 1, "Удалённая", 1)
	addTopic(t, pool, 6, 4, "Скрытая", 1)
	addTopic(t, pool, 7, 4, "Скрытая архивная", 1)
	addArticle(t, pool, 8, 1, "Статья", 1)
	archive(t, pool, "id IN (2, 4, 7)")
	deleteTopics(t, pool, "id = 5")
	for i, want := range []string{"Статья, Обычная", "Статья, Со склада, Обычная", "Архивная", "Архив склада, Архивная"} {
		list := lists[i]
		address := list + "?mode=sort"
		for name, b := range map[string]apptest.Browser{"guest": p.guest, "member": p.member, "insider": p.insider} {
			if _, body := b.Get(list); strings.Contains(body, "Разобрать") {
				t.Errorf("%s: a %s has the button", list, name)
			}
			resp, _ := b.Get(address)
			expectStatus(t, name+" "+address, resp, http.StatusNotFound)
		}
		_, body := p.admin.Get(list)
		expect(t, list+" button", texts(sortLink, body), address)
		_, body = p.admin.Get(address)
		expect(t, address, texts(sortName, body), want)
		if strings.Contains(body, `href="/topics/1/"`) || strings.Contains(body, "pages.js") || !strings.Contains(body, `href="`+list+`">Готово</a>`) {
			t.Errorf("%s: wrong links or scripts", address)
		}
		for _, query := range []string{"?mode=", "?mode=x", "?mode=sort&year=x", "?mode=sort&year=0000", "?mode=sort&year=20100", "?mode=sort&replies=2",
			"?mode=sort&page=0", "?mode=sort&page=x", "?mode=sort&year=%zz"} {
			resp, _ := p.admin.Get(list + query)
			expectStatus(t, list+query, resp, http.StatusNotFound)
		}
	}
	_, body := p.admin.Get("/topics/?filter=unanswered")
	expect(t, "button of the unanswered topics", texts(sortLink, body), "/topics/?mode=sort&amp;replies=0")
	resp, _ := p.admin.Get("/channels/4/?mode=sort")
	expectStatus(t, "hidden channel", resp, http.StatusNotFound)
}

func TestSortingFilters(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	// The topics have the last posts at the sides of the New Year of the club: 18:00 UTC in 2012 and 19:00 UTC in 2016.
	for i, tt := range []struct {
		title, last string
		posts       int
	}{
		{"Конец 2012", "2012-12-31 17:59:59+00", 1},
		{"Начало 2013", "2012-12-31 18:00:00+00", 2},
		{"Три сообщения 2013", "2013-05-05 12:00+00", 3},
		{"Конец 2016", "2016-12-31 18:59:59+00", 3},
		{"Начало 2017", "2016-12-31 19:00:00+00", 1},
	} {
		id := int64(i + 1)
		addTopic(t, pool, id, 1, tt.title, tt.posts)
		exec(t, pool, "UPDATE posts SET created_at = $2 WHERE id = (SELECT last_post_id FROM topics WHERE id = $1)", id, tt.last)
	}
	addTopic(t, pool, 6, 2, "Другой канал", 1)
	addTopic(t, pool, 7, 1, "Архивная", 1)
	archive(t, pool, "id = 7")
	exec(t, pool, "UPDATE topics SET pinned = true WHERE id = 2")

	const all = " 2017 5,  2016 4,  2013 3,  2012 1"
	for _, tt := range []struct{ query, topics, years, choice string }{
		{"", "Начало 2013, Начало 2017, Конец 2016, Три сообщения 2013, Конец 2012", all, "Любое число ответов"},
		{"&year=&replies=", "Начало 2013, Начало 2017, Конец 2016, Три сообщения 2013, Конец 2012", all, "Любое число ответов"},
		{"&year=2016", "Начало 2013, Конец 2016, Три сообщения 2013, Конец 2012", " 2017 5, selected 2016 4,  2013 3,  2012 1", "2016 и раньше · 4, Любое число ответов"},
		{"&year=2012", "Конец 2012", " 2017 5,  2016 4,  2013 3, selected 2012 1", "2012 и раньше · 1, Любое число ответов"},
		{"&replies=0", "Начало 2017, Конец 2012", all, "Без ответов"},
		{"&replies=1", "Начало 2013, Начало 2017, Конец 2012", all, "Не больше одного ответа"},
		{"&year=2013&replies=1", "Начало 2013, Конец 2012", " 2017 5,  2016 4, selected 2013 3,  2012 1", "2013 и раньше · 3, Не больше одного ответа"},
		{"&year=2015", "Начало 2013, Три сообщения 2013, Конец 2012", " 2017 5,  2016 4, selected 2015 3,  2013 3,  2012 1", "2015 и раньше · 3, Любое число ответов"},
		{"&year=2010", "", all + ", selected 2010 0", "2010 и раньше · 0, Любое число ответов"},
		{"&year=2030", "Начало 2013, Начало 2017, Конец 2016, Три сообщения 2013, Конец 2012", "selected 2030 5, " + all, "2030 и раньше · 5, Любое число ответов"},
	} {
		_, body := p.admin.Get("/channels/1/?mode=sort" + tt.query)
		expect(t, tt.query+" topics", texts(sortName, body), tt.topics)
		expect(t, tt.query+" years", texts(sortYear, body), tt.years)
		expect(t, tt.query+" choices", texts(sortChoice, body), tt.choice)
		if strings.Contains(body, noSuchTopics) != (tt.topics == "") {
			t.Errorf("%s: wrong message", tt.query)
		}
	}
	_, body := p.admin.Get("/topics/?mode=sort")
	expect(t, "years of all channels", texts(sortYear, body), " 2017 6,  2016 5,  2013 4,  2012 2,  2010 1")
	_, body = p.admin.Get("/topics/archive/?mode=sort")
	expect(t, "years of the archive", texts(sortYear, body), " 2010 1")
}

func TestSortingPages(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) SELECT n, 1, 'Тема ' || n FROM generate_series(1, 201) n")
	exec(t, pool, "INSERT INTO posts (topic_id, author_id, html, source, created_at) SELECT id, 1, 'x', 'x', '2010-06-12' FROM topics")
	const address = "/channels/1/?mode=sort&year=2010&replies=0"
	link := `href="` + strings.ReplaceAll(address, "&", "&amp;") + "&amp;page="
	_, body := p.admin.Get(address)
	if names := strings.Split(texts(sortName, body), ", "); len(names) != 100 || !strings.Contains(body, link+`2">Дальше`) || !strings.Contains(body, link+`3"`) {
		t.Errorf("first page: %d topics or wrong links", len(names))
	}
	_, body = p.admin.Get(address + "&page=3")
	expect(t, "last page", texts(sortName, body), "Тема 1")
	for _, page := range []int{4, 90} {
		resp, body := p.admin.Get(address + "&page=" + strconv.Itoa(page))
		expect(t, "after the last page", resp.URL.RequestURI()+" "+texts(sortName, body), address+"&page=3 Тема 1")
	}
	exec(t, pool, "UPDATE topics SET archived_at = now()")
	resp, body := p.admin.Get(address + "&page=3")
	expect(t, "after all topics", resp.URL.RequestURI(), address)
	if !strings.Contains(body, noSuchTopics) {
		t.Error("no message after all topics")
	}
}
