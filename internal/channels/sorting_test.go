package channels_test

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	listMenu   = regexp.MustCompile(`(?s)<details class="action-menu">(.*?)</details>`)
	menuItem   = regexp.MustCompile(`(?s)<(?:a href|button name="action" value)="([^"]*)">\s*<svg.*?</svg>\s*([^<]*?)\s*</`)
	sortName   = regexp.MustCompile(`<label for="pick-\d+">([^<]*)</label>`)
	sortYear   = regexp.MustCompile(`<option value="\d+"(?: (selected))?>(\d+) и раньше · (\d+)</option>`)
	sortChoice = regexp.MustCompile(`<option value="\w*" selected>([^<]*)</option>`)
)

// listActions returns the items of the menu «⋯», or nothing if the page has no menu.
func listActions(body string) string {
	return html.UnescapeString(texts(menuItem, strings.Join(listMenu.FindAllString(body, -1), "")))
}

const noSuchTopics = "Нет тем с такими условиями."

func TestSortingAccess(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	lists := []string{"/channels/1/", "/topics/", "/channels/1/archive/", "/topics/archive/"}
	const inMenu = "remove Убрать из бокового меню"
	for i, list := range lists {
		_, body := p.admin.Get(list)
		expect(t, "menu of the empty list "+list, listActions(body), []string{inMenu, "", "", ""}[i])
		if strings.Count(body, "action-menu") > 0 && i > 0 {
			t.Errorf("%s: an empty menu", list)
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
			_, body := b.Get(list)
			actions := ""
			if i == 0 && name != "guest" {
				actions = inMenu
			}
			expect(t, name+": menu of "+list, listActions(body), actions)
			if actions == "" && strings.Contains(body, "action-menu") {
				t.Errorf("%s: a %s has an empty menu", list, name)
			}
			resp, _ := b.Get(address)
			expectStatus(t, name+" "+address, resp, http.StatusNotFound)
		}
		_, body := p.admin.Get(list)
		actions := address + " Выбрать темы"
		if i == 0 {
			actions = inMenu + ", " + actions
		}
		expect(t, "menu of "+list, listActions(body), actions)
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
	expect(t, "menu of the unanswered topics", listActions(body), "/topics/?mode=sort&replies=0 Выбрать темы")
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

var (
	sortScope    = regexp.MustCompile(`data-scope="([^"]*)"`)
	sortButtons  = regexp.MustCompile(`data-(?:sort|dialog)="([^"]*)"`)
	sortAudience = regexp.MustCompile(`value="(\d+)" data-audience="([^"]*)"`)
)

// scope has the fields of an action for a whole list, as pairs for admin.expect.
func scope(t *testing.T, value string) []string {
	t.Helper()
	values, err := url.ParseQuery(html.UnescapeString(value))
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	for name := range values {
		fields = append(fields, name, values.Get(name))
	}
	return fields
}

func TestSortingPage(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for id := range int64(3) {
		addTopic(t, pool, id+1, id+1, "Тема", 1)
		addTopic(t, pool, id+11, id+1, "Архивная", 1)
	}
	archive(t, pool, "id > 10")
	const usual, archived = "close, move-dialog, archive, delete", "move-dialog, unarchive, delete"
	for address, want := range map[string]struct{ buttons, audiences string }{
		"/channels/2/":         {usual, "2 members-0"},
		"/topics/":             {usual, "3 group-1, 2 members-0, 1 all-0"},
		"/channels/1/archive/": {archived, "11 all-0"},
		"/topics/archive/":     {archived, "13 group-1, 12 members-0, 11 all-0"},
	} {
		_, body := p.admin.Get(address + "?mode=sort")
		expect(t, address+" buttons", texts(sortButtons, body), want.buttons)
		expect(t, address+" audiences", texts(sortAudience, body), want.audiences)
		if strings.Contains(body, "data-all-channels") != strings.HasPrefix(address, "/topics/") || strings.Contains(body, "pick-all") {
			t.Errorf("%s: wrong marks of the list", address)
		}
		if strings.Contains(body, "· темы уже здесь") != strings.HasPrefix(address, "/channels/") || !strings.Contains(body, "Темы увидят все, включая гостей.") {
			t.Errorf("%s: wrong window for the move", address)
		}
	}
}

func TestWholeList(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	// Topics 1 to 8 agree with the filters of the test. Each of the others has one difference.
	for id := range int64(8) {
		addTopic(t, pool, id+1, 1, "Старая", 2)
	}
	addTopic(t, pool, 11, 1, "Новая", 1)
	exec(t, pool, "UPDATE posts SET created_at = '2016-01-01' WHERE topic_id = 11")
	addTopic(t, pool, 12, 1, "Обсуждаемая", 3)
	addTopic(t, pool, 13, 2, "Другой канал", 1)
	addTopic(t, pool, 14, 1, "Архивная", 1)
	addTopic(t, pool, 15, 1, "Удалённая", 1)
	addTopic(t, pool, 16, 4, "Скрытая", 1)
	archive(t, pool, "id = 14")
	deleteTopics(t, pool, "id = 15")
	exec(t, pool, "UPDATE topics SET pinned = id < 3, closed = id IN (3, 4)")
	a := admin{t, p.admin, userID(t, pool, "owner")}
	before := topicStates(t, pool)

	list := func(channel, archive, year, replies, count string) []string {
		return []string{"scope", "list", "list_channel", channel, "archive", archive, "year", year, "replies", replies, "count", count}
	}
	all := func(action, opposite, ids string, fields []string) {
		t.Helper()
		want := `{"topics":[` + ids + `]}`
		status, body := a.list(action, fields)
		expect(t, action, strconv.Itoa(status)+" "+body, "200 "+want)
		if topicStates(t, pool) == before {
			t.Errorf("%s: no change", action)
		}
		a.expect("undo of "+action, want, opposite, strings.ReplaceAll(ids, ",", " "))
		expect(t, "state after the undo of "+action, topicStates(t, pool), before)
	}
	const old = "1,2,3,4,5,6,7,8"
	all("archive", "unarchive", old, list("1", "", "2015", "1", "8"))
	all("delete", "restore", old, list("1", "", "2015", "1", "8"))
	all("close", "open", "1,2,5,6,7,8", list("1", "", "2015", "1", "8"))
	all("archive", "unarchive", old+",13", list("0", "", "2015", "1", "9"))
	all("archive", "unarchive", old+",11,12,13", list("0", "", "", "", "11"))
	all("delete", "restore", "13", list("0", "", "2015", "0", "1"))
	all("unarchive", "archive", "14", list("0", "1", "", "", "1"))
	all("delete", "restore", "14", list("1", "1", "2010", "0", "1"))

	status, body := a.list("move", append(list("0", "", "2015", "1", "9"), "channel", "2"))
	expect(t, "move", strconv.Itoa(status)+" "+body, `200 {"topics":[1,2,3,4,5,6,7,8],"old_channels":[1,1,1,1,1,1,1,1]}`)
	a.expect("undo of the move", `{"topics":[1,2,3,4,5,6,7,8]}`, "move-back", "1 2 3 4 5 6 7 8", "channel", "2", "old_channels", "1 1 1 1 1 1 1 1")
	expect(t, "state after the undo of the move", topicStates(t, pool), before)

	for _, tt := range []struct {
		name, action string
		fields       []string
		status       int
	}{
		{"more topics", "archive", list("1", "", "2015", "1", "7"), 409},
		{"fewer topics", "archive", list("1", "", "2015", "1", "9"), 409},
		{"hidden channel", "archive", list("4", "", "", "", "1"), 409},
		{"topics without an effect are in the number", "close", list("1", "", "2015", "1", "6"), 409},
		{"hidden target", "move", append(list("1", "", "2015", "1", "8"), "channel", "4"), 422},
		{"no number", "archive", list("1", "", "", "", ""), 400},
		{"no channel", "archive", list("", "", "", "", "10"), 400},
		{"wrong year", "archive", list("1", "", "x", "", "10"), 400},
		{"wrong replies", "archive", list("1", "", "", "5", "10"), 400},
		{"wrong part", "archive", list("1", "x", "", "", "10"), 400},
		{"topics and a list", "archive", append(list("1", "", "2015", "1", "8"), "topics", "1"), 400},
		{"undo of a move", "move-back", append(list("1", "", "2015", "1", "8"), "channel", "1", "old_channels", ""), 400},
	} {
		status, body := a.list(tt.action, tt.fields)
		if status != tt.status || status == 409 && body != "Список изменился. Обновите страницу." {
			t.Errorf("%s: %d %q", tt.name, status, body)
		}
	}
	if status, _ := (admin{t, p.member, userID(t, pool, "member")}).list("archive", list("1", "", "2015", "1", "8")); status != http.StatusNotFound {
		t.Errorf("member: status %d", status)
	}
	expect(t, "state after the rejections", topicStates(t, pool), before)
}

func TestManyTopicsOfList(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) SELECT n, 1, 'Тема' FROM generate_series(1, 2100) n")
	exec(t, pool, `INSERT INTO posts (topic_id, author_id, html, source, created_at)
		SELECT id, 1, 'x', 'x', CASE WHEN id <= 2000 THEN '2015-06-12' ELSE '2020-06-12' END::timestamptz FROM topics`)
	before := topicStates(t, pool)
	_, body := p.admin.Get("/channels/1/?mode=sort&year=2015")
	if !strings.Contains(body, "Выбрать все 2000 тем") {
		t.Error("no button for all topics")
	}
	a := admin{t, p.admin, userID(t, pool, "owner")}
	status, answer := a.list("archive", scope(t, sortScope.FindStringSubmatch(body)[1]))
	expect(t, "archive", strconv.Itoa(status)+" "+value(t, pool, "SELECT count(*) || ' ' || max(id) FROM topics WHERE archived_at IS NOT NULL"), "200 2000 2000")
	ids := strings.NewReplacer(`{"topics":[`, "", "]}", "", ",", " ").Replace(answer)
	status, _ = a.do("unarchive", ids)
	if status != http.StatusOK || topicStates(t, pool) != before {
		t.Errorf("undo: status %d or a wrong state", status)
	}
}

// A comment comes while the action waits for the lock, and takes the topic out of the filter.
func TestListChangesDuringAction(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 2)
	addTopic(t, pool, 2, 1, "Другая", 2)
	a := admin{t, p.admin, userID(t, pool, "owner")}
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), "INSERT INTO posts (topic_id, author_id, html, source) VALUES (1, 1, 'x', 'x')"); err != nil {
		t.Fatal(err)
	}
	status := make(chan int)
	go func() {
		got, _ := a.list("archive", []string{"scope", "list", "list_channel", "1", "replies", "1", "count", "2"})
		status <- got
	}()
	for isWaiting := false; !isWaiting; {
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
	expect(t, "archived topics", value(t, pool, "SELECT count(*)::text FROM topics WHERE archived_at IS NOT NULL"), "0")
}
