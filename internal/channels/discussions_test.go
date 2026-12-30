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
	topicChannel = regexp.MustCompile(`(?s)<a class="topic-channel" href="/channels/(\d+)/">.*?<span>([^<]*)</span></a>`)
	openTab      = regexp.MustCompile(`aria-current="page">([^<>]*) <span class="count">(\d+)</span></a>`)
	openMenu     = regexp.MustCompile(`(?s)<a href="([^"]*)" aria-current="page">\s*<(?:svg|span)`)
)

func TestDiscussionAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	// Each channel has a discussion with a comment, a discussion without comments and an article without comments.
	for channel := range int64(4) {
		id := strconv.FormatInt(channel+1, 10)
		addTopic(t, pool, 10*channel+11, channel+1, "Беседа "+id, 2)
		addTopic(t, pool, 10*channel+12, channel+1, "Вопрос "+id, 1)
		addTopic(t, pool, 10*channel+13, channel+1, "Статья "+id, 1)
	}
	addTopic(t, pool, 99, 1, "Без постов", 0)
	exec(t, pool, "UPDATE topics SET kind = 'article' WHERE title LIKE 'Статья%'")
	exec(t, pool, "INSERT INTO channel_menu_choices SELECT id, 1, false FROM users")

	const (
		first  = "Статья 1, Вопрос 1, Беседа 1"
		second = "Статья 2, Вопрос 2, Беседа 2, "
		third  = "Статья 3, Вопрос 3, Беседа 3, "
	)
	insider := "3 Тайна, 3 Тайна, 3 Тайна, 2 Склад, 2 Склад, 2 Склад, 1 Походы, 1 Походы, 1 Походы"
	for _, tt := range []struct {
		name                     string
		b                        apptest.Browser
		topics, channels, counts string
		hidden                   []string
	}{
		{"guest", p.guest, first, "1 Походы, 1 Походы, 1 Походы", "Все темы 3, Без ответов 2", []string{"Склад", "Тайна", "Архив"}},
		{"member", p.member, second + first, "2 Склад, 2 Склад, 2 Склад, 1 Походы, 1 Походы, 1 Походы", "Все темы 6, Без ответов 4", []string{"Тайна", "Архив"}},
		{"insider", p.insider, third + second + first, insider, "Все темы 9, Без ответов 6", []string{"Архив"}},
		{"admin", p.admin, third + second + first, insider, "Все темы 9, Без ответов 6", []string{"Архив"}},
	} {
		resp, body := tt.b.Get("/topics/")
		expectStatus(t, tt.name, resp, http.StatusOK)
		expect(t, tt.name+": topics", texts(topicName, body), tt.topics)
		expect(t, tt.name+": channels", texts(topicChannel, body), tt.channels)
		expect(t, tt.name+": counts", texts(tabCount, body), tt.counts)
		if got, want := strings.Count(body, `class="topic-kind">Статья</span>`), strings.Count(tt.topics, "Статья"); got != want {
			t.Errorf("%s: %d topics have the mark of an article, want %d", tt.name, got, want)
		}
		_, unanswered := tt.b.Get("/topics/?filter=unanswered")
		expect(t, tt.name+": topics without replies", texts(topicName, unanswered), regexp.MustCompile(`, Беседа \d`).ReplaceAllString(tt.topics, ""))
		expect(t, tt.name+": counts of the second tab", texts(tabCount, unanswered), tt.counts)
		for _, name := range tt.hidden {
			if strings.Contains(body+unanswered, name) {
				t.Errorf("%s sees the channel %s", tt.name, name)
			}
		}
	}
}

func TestDiscussions(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	resp, body := p.guest.Get("/topics/")
	expectStatus(t, "no topics", resp, http.StatusOK)
	if !strings.Contains(body, "Тем пока нет.") || texts(tabCount, body) != "Все темы 0, Без ответов 0" {
		t.Error("wrong page without topics")
	}

	addTopic(t, pool, 10, 1, "Закреплённая", 2)
	addTopic(t, pool, 20, 1, "Равная", 2)
	addTopic(t, pool, 30, 1, "Равная новее", 2)
	addTopic(t, pool, 40, 1, "Старая с новым ответом", 2)
	exec(t, pool, "UPDATE topics SET pinned = true, closed = true WHERE id = 10")
	exec(t, pool, "UPDATE topics SET kind = 'article' WHERE id = 40")
	exec(t, pool, "UPDATE posts SET created_at = '2009-01-01' WHERE topic_id = 10")
	exec(t, pool, "UPDATE posts SET created_at = '2011-01-01' WHERE id = 401")
	resp, body = p.guest.Get("/topics/?filter=unanswered")
	expectStatus(t, "no topics without replies", resp, http.StatusOK)
	if !strings.Contains(body, "Тем без ответов нет.") || texts(tabCount, body) != "Все темы 4, Без ответов 0" {
		t.Error("wrong page without unanswered topics")
	}
	_, body = p.guest.Get("/topics/?filter=")
	expect(t, "order", texts(topicName, body), "Старая с новым ответом, Равная новее, Равная, Закреплённая")
	expect(t, "menu", texts(openMenu, body), "/topics/")
	expect(t, "tab", texts(openTab, body), "Все темы 4")
	for text, count := range map[string]int{"<title>Обсуждения — Турклуб «Спутник»</title>": 1, "<h1>Обсуждения</h1>": 1, "Закреплена.": 0,
		"Закрыта.": 1, "тема создана в</span> 2010": 1, `class="list-head"`: 0, "Дальше": 0} {
		if got := strings.Count(body, text); got != count {
			t.Errorf("%q: %d times, want %d", text, got, count)
		}
	}
	_, body = p.guest.Get("/topics/10/")
	expect(t, "menu on the page of a topic", texts(openMenu, body), "/channels/1/")

	for id := range int64(26) {
		addTopic(t, pool, 100+id, 1, "Вопрос "+strconv.FormatInt(id, 10), 1)
	}
	exec(t, pool, "UPDATE posts SET created_at = '2012-01-01' WHERE topic_id >= 100")
	for _, tt := range []struct{ address, tab, name, first, last, next string }{
		{"/topics/", "Все темы 30", "<b>Все темы</b> <span class=\"list-count\">· 30 тем</span>", "Вопрос 25", "Вопрос 1", "/topics/?page=2"},
		{"/topics/?page=2", "Все темы 30", "<b>Все темы</b>", "Вопрос 0", "Закреплённая", ""},
		{"/topics/?filter=unanswered", "Без ответов 26", "<b>Без ответов</b> <span class=\"list-count\">· 26 тем</span>", "Вопрос 25", "Вопрос 1", "/topics/?filter=unanswered&amp;page=2"},
		{"/topics/?filter=unanswered&page=2", "Без ответов 26", "<b>Без ответов</b>", "Вопрос 0", "Вопрос 0", ""},
	} {
		_, body := p.guest.Get(tt.address)
		names := strings.Split(texts(topicName, body), ", ")
		expect(t, tt.address+": first topic", names[0], tt.first)
		expect(t, tt.address+": last topic", names[len(names)-1], tt.last)
		expect(t, tt.address+": tab", texts(openTab, body), tt.tab)
		if !strings.Contains(body, `class="list-head list-head-late"`) {
			t.Errorf("%s: the page numbers do not wait for the scroll", tt.address)
		}
		if !strings.Contains(body, tt.name) {
			t.Errorf("%s: no name of the tab above the list", tt.address)
		}
		if tt.next == "" == strings.Contains(body, "Дальше") || !strings.Contains(body, `href="`+tt.next+`">Дальше`) && tt.next != "" {
			t.Errorf("%s: wrong link to the next page", tt.address)
		}
		for _, address := range []string{`href="/topics/"`, `href="/topics/?filter=unanswered"`} {
			if !strings.Contains(body, address) {
				t.Errorf("%s: no tab with %s", tt.address, address)
			}
		}
	}

	for _, page := range []string{"?filter=other", "?page=0", "?page=x", "?page=3", "?filter=unanswered&page=3", "?filter=%zz", "?a;b"} {
		resp, _ := p.guest.Get("/topics/" + page)
		expectStatus(t, page, resp, http.StatusNotFound)
	}
	exec(t, pool, "ALTER TABLE topics RENAME TO broken")
	resp, _ = p.guest.Get("/topics/")
	expectStatus(t, "no table", resp, http.StatusInternalServerError)
}
