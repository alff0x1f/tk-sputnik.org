package channels_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/app"
	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	rowName    = regexp.MustCompile(`<h2><a href="/channels/\d+/">([^<]*)</a></h2>`)
	menuBlock  = regexp.MustCompile(`(?s)<div class="menu-channels">(.*?)</div>`)
	menuName   = regexp.MustCompile(`<span>([^<]*)</span>\s*<small>\d+</small></a>`)
	menuTopics = regexp.MustCompile(`<span>([^<]*)</span>\s*<small>(\d+)</small></a>`)
	menuSwitch = regexp.MustCompile(`role="switch" aria-checked="(\w+)" aria-label="В меню · ([^"]*)" name="action" value="(\w+)"`)
	tabCount   = regexp.MustCompile(`>([^<>]*) <span class="count">(\d+)</span></a>`)
)

func texts(re *regexp.Regexp, body string) string {
	var found []string
	for _, match := range re.FindAllStringSubmatch(body, -1) {
		found = append(found, strings.Join(match[1:], " "))
	}
	return strings.Join(found, ", ")
}

func menu(body string) string {
	block := menuBlock.FindStringSubmatch(body)
	if block == nil || !strings.Contains(block[1], "Все каналы") {
		return "no menu"
	}
	return texts(menuName, block[1])
}

func expect(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %q, want %q", name, got, want)
	}
}

func expectStatus(t *testing.T, name string, resp apptest.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Errorf("%s: status %d, want %d", name, resp.StatusCode, want)
	}
}

func exec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

type people struct {
	guest, member, insider, admin apptest.Browser
}

// start makes channels with the IDs 1 to 4, all in the menu by default. Their order in the lists is different.
func start(t *testing.T) (*pgxpool.Pool, string, people) {
	t.Helper()
	return startWithMedia(t, t.TempDir())
}

func startWithMedia(t *testing.T, mediaDir string) (*pgxpool.Pool, string, people) {
	t.Helper()
	pool, address := apptest.StartWithMedia(t, mediaDir)
	p := people{admin: apptest.Register(t, address, "owner"), member: apptest.Register(t, address, "member"),
		insider: apptest.Register(t, address, "insider"), guest: apptest.NewBrowser(t, address)}
	exec(t, pool, "INSERT INTO groups (name) VALUES ('Инструкторы')")
	exec(t, pool, "INSERT INTO group_members SELECT 1, id FROM users WHERE username = 'insider'")
	exec(t, pool, `INSERT INTO channels (name, description, position, audience, group_id, hidden_at, in_menu) VALUES
		('Походы', 'Общие маршруты', 4, 'all', NULL, NULL, true),
		('Склад', 'Дела клуба', 3, 'members', NULL, NULL, true),
		('Тайна', 'Общие планы 100%', 2, 'group', 1, NULL, true),
		('Архив', 'Общие бумаги', 1, 'all', NULL, now(), true)`)
	// The tests give low IDs to their own topics and posts. On the site, new IDs are also above all others.
	exec(t, pool, "ALTER SEQUENCE topics_id_seq RESTART 10000")
	exec(t, pool, "ALTER SEQUENCE posts_id_seq RESTART 100000")
	return pool, address, p
}

func TestAccess(t *testing.T) {
	t.Parallel()
	pool, address, p := start(t)
	tests := []struct {
		name                    string
		b                       apptest.Browser
		list, tabs, found, tabQ string
		open                    []int
	}{
		{"guest", p.guest, "Походы", "", "Походы", "", []int{200, 404, 404, 404}},
		{"member", p.member, "Склад, Походы", "Все 2, В меню 2", "Походы", "Все 1, В меню 1", []int{200, 200, 404, 404}},
		{"insider", p.insider, "Тайна, Склад, Походы", "Все 3, В меню 3", "Тайна, Походы", "Все 2, В меню 2", []int{200, 200, 200, 404}},
		{"admin", p.admin, "Тайна, Склад, Походы", "Все 3, В меню 3", "Тайна, Походы", "Все 2, В меню 2", []int{200, 200, 200, 404}},
	}
	for _, tt := range tests {
		for _, address := range []string{"/channels/", "/channels/?tab=menu"} {
			resp, body := tt.b.Get(address)
			expectStatus(t, tt.name, resp, http.StatusOK)
			expect(t, tt.name+" list", texts(rowName, body), tt.list)
			expect(t, tt.name+" tabs", texts(tabCount, body), tt.tabs)
			expect(t, tt.name+" menu", menu(body), tt.list)
			if strings.Contains(body, "Архив") || strings.Contains(body, "Инструкторы") != strings.Contains(tt.list, "Тайна") {
				t.Errorf("%s: wrong closed names in the page", tt.name)
			}
			if tt.name == "guest" && strings.Contains(body, "В меню") {
				t.Error("a guest sees the button or the tab")
			}
		}
		_, body := tt.b.Get("/channels/?q=" + url.QueryEscape(" оБЩИЕ "))
		expect(t, tt.name+" search", texts(rowName, body), tt.found)
		expect(t, tt.name+" search tabs", texts(tabCount, body), tt.tabQ)
		for i, want := range tt.open {
			page := "/channels/" + string(rune('1'+i)) + "/"
			resp, body := tt.b.Get(page)
			expectStatus(t, tt.name+" "+page, resp, want)
			if want == http.StatusOK && (!strings.Contains(body, "Тем пока нет.") || strings.Contains(body, page+"menu") == (tt.name == "guest")) {
				t.Errorf("%s: wrong page %s", tt.name, page)
			}
			postStatus := want
			if tt.name == "guest" {
				postStatus = http.StatusNotFound
			}
			resp, _ = tt.b.Post(page+"menu", address, url.Values{"action": {"add"}})
			expectStatus(t, tt.name+" POST "+page, resp, postStatus)
		}
	}
	for _, page := range []string{"/channels/99/", "/channels/x/", "/channels/99999999999999999999/"} {
		resp, _ := p.admin.Get(page)
		expectStatus(t, page, resp, http.StatusNotFound)
	}
	resp, _ := p.guest.Post("/channels/1/menu", "https://evil.example", nil)
	expectStatus(t, "guest from another site", resp, http.StatusNotFound)
	resp, _ = p.member.Post("/channels/1/menu", "https://evil.example", url.Values{"action": {"remove"}})
	expectStatus(t, "member from another site", resp, http.StatusForbidden)

	expectList := func(name string, b apptest.Browser, want string) {
		t.Helper()
		_, body := b.Get("/channels/")
		expect(t, name, texts(rowName, body), want)
		expect(t, name+" menu", menu(body), want)
	}
	exec(t, pool, "DELETE FROM group_members")
	expectList("former insider", p.insider, "Склад, Походы")
	exec(t, pool, "UPDATE users SET role = 'admin' WHERE username = 'member'")
	expectList("new admin", p.member, "Тайна, Склад, Походы")
	exec(t, pool, "UPDATE channels SET audience = 'members', group_id = NULL WHERE id = 1")
	expectList("guest after a change of the audience", p.guest, "")
	exec(t, pool, "UPDATE channels SET hidden_at = NULL, audience = 'all' WHERE id = 4")
	expectList("guest after the channel is shown", p.guest, "Архив")
}

func TestSearchAndMessages(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for query, want := range map[string]string{"%25": "Тайна", "_": "", "%00": "", "%ff": "", "ТАЙ": "Тайна"} {
		resp, body := p.insider.Get("/channels/?q=" + query)
		expectStatus(t, query, resp, http.StatusOK)
		expect(t, query, texts(rowName, body), want)
		if (want == "") != strings.Contains(body, "Каналы не найдены.") {
			t.Errorf("%s: wrong message", query)
		}
	}
	exec(t, pool, "INSERT INTO channel_menu_choices (user_id, channel_id, in_menu) SELECT u.id, c.id, false FROM users u, channels c WHERE username = 'member'")
	_, body := p.member.Get("/channels/?tab=menu")
	if !strings.Contains(body, "Выберите каналы на вкладке «Все», чтобы добавить их в меню.") {
		t.Error("no message for an empty menu")
	}
	expect(t, "empty menu", menu(body), "")
	exec(t, pool, "UPDATE channels SET hidden_at = now()")
	for _, address := range []string{"/channels/", "/channels/?tab=menu"} {
		if _, body := p.member.Get(address); !strings.Contains(body, "Каналов пока нет.") {
			t.Errorf("%s: no message without channels", address)
		}
	}
}

func TestChangeMenu(t *testing.T) {
	t.Parallel()
	pool, address, p := start(t)
	q := url.QueryEscape("о")
	form := url.Values{"action": {"remove"}, "from": {"list"}, "q": {"о"}, "tab": {"menu"}}
	for range 2 {
		resp, body := p.member.Post("/channels/1/menu", address, form)
		expect(t, "address", resp.URL.RequestURI(), "/channels/?q="+q+"&tab=menu")
		expect(t, "tab", texts(rowName, body), "")
		expect(t, "menu", menu(body), "Склад")
	}
	_, body := p.member.Get("/channels/")
	expect(t, "tabs", texts(tabCount, body), "Все 2, В меню 1")
	expect(t, "switches", texts(menuSwitch, body), "true Склад remove, false Походы add")
	_, body = p.member.Get("/channels/1/")
	expect(t, "switch on the channel page", texts(menuSwitch, body), "")
	expect(t, "menu of the channel page", listActions(body), "add Показывать в боковом меню")
	_, body = p.insider.Get("/")
	expect(t, "menu of another member", menu(body), "Тайна, Склад, Походы")

	marked := func(name, page string) {
		t.Helper()
		_, body := p.member.Get("/channels/1/")
		if strings.Count(body, `aria-current="page"`) != 1 || !regexp.MustCompile(`href="`+page+`"\s+aria-current="page"`).MatchString(body) {
			t.Errorf("%s: %s is not marked", name, page)
		}
	}
	marked("not in the menu", "/channels/")
	for range 2 {
		resp, body := p.member.Post("/channels/1/menu", address, url.Values{"action": {"add"}, "from": {"https://evil.example"}, "tab": {"//evil.example"}})
		expect(t, "address", resp.URL.String(), address+"/channels/1/")
		expect(t, "menu", menu(body), "Склад, Походы")
	}
	marked("in the menu", "/channels/1/")

	resp, _ := p.member.Post("/channels/1/menu", address, url.Values{"action": {"remove"}, "from": {"list"}, "q": {"a\x00\xff"}, "tab": {"//evil.example"}})
	expectStatus(t, "wrong bytes", resp, http.StatusOK)
	if resp.URL.Host != strings.TrimPrefix(address, "http://") || resp.URL.Path != "/channels/" {
		t.Errorf("the form opened %s", resp.URL)
	}
	resp, _ = p.member.Post("/channels/1/menu", address, nil)
	expectStatus(t, "no action", resp, http.StatusBadRequest)

	exec(t, pool, "INSERT INTO channels (name, description, position, audience) VALUES ('Новый', '', 9, 'all')")
	_, body = p.member.Get("/")
	expect(t, "new channel", menu(body), "Склад")
}

func TestDefaultMenu(t *testing.T) {
	t.Parallel()
	pool, address, p := start(t)
	exec(t, pool, "UPDATE channels SET in_menu = false")
	exec(t, pool, "INSERT INTO channels (name, description, position, audience) VALUES ('Вода', '', 5, 'all')")
	newcomer := apptest.Register(t, address, "newcomer")
	expectMenus := func(name, guest, newcomerMenu, member string) {
		t.Helper()
		for _, tt := range []struct {
			name, want string
			b          apptest.Browser
		}{{"guest", guest, p.guest}, {"newcomer", newcomerMenu, newcomer}, {"member", member, p.member}} {
			_, body := tt.b.Get("/channels/?tab=menu")
			expect(t, name+": menu of "+tt.name, menu(body), tt.want)
			if tt.name != "guest" {
				expect(t, name+": tab of "+tt.name, texts(rowName, body), tt.want)
				expect(t, name+": counts of "+tt.name, texts(tabCount, body),
					fmt.Sprintf("Все 3, В меню %d", len(strings.FieldsFunc(tt.want, func(r rune) bool { return r == ',' }))))
			}
		}
	}
	setDefault := func(id int, action string) {
		t.Helper()
		resp, _ := p.admin.Post(fmt.Sprintf("/admin/channels/%d/menu", id), address, url.Values{"action": {action}})
		expectStatus(t, "change the default", resp, http.StatusOK)
	}
	choose := func(id int, action string) {
		t.Helper()
		resp, _ := p.member.Post(fmt.Sprintf("/channels/%d/menu", id), address, url.Values{"action": {action}})
		expectStatus(t, "choose", resp, http.StatusOK)
	}

	expectMenus("no defaults", "", "", "")
	setDefault(1, "add")
	setDefault(2, "add")
	setDefault(3, "add")
	setDefault(4, "add")
	expectMenus("defaults", "Походы", "Склад, Походы", "Склад, Походы")
	choose(5, "add")
	choose(1, "remove")
	expectMenus("choices", "Походы", "Склад, Походы", "Склад, Вода")
	setDefault(5, "add")
	expectMenus("a new default", "Походы, Вода", "Склад, Походы, Вода", "Склад, Вода")
	choose(2, "add")
	for id := 1; id <= 5; id++ {
		setDefault(id, "remove")
	}
	expectMenus("no defaults again", "", "", "Склад, Вода")
	setDefault(1, "add")
	expectMenus("a removed channel", "Походы", "Походы", "Склад, Вода")
	exec(t, pool, "UPDATE channels SET hidden_at = now() WHERE id = 5")
	_, body := p.member.Get("/")
	expect(t, "a hidden channel", menu(body), "Склад")
	exec(t, pool, "UPDATE channels SET audience = 'group', group_id = 1 WHERE id = 2")
	_, body = p.member.Get("/")
	expect(t, "a closed channel", menu(body), "")
}

// logBuffer is safe for a server that writes a record after the browser gets the page.
type logBuffer struct {
	mu   sync.Mutex
	text strings.Builder
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.text.Write(p)
}

// take returns the records and removes them from the buffer.
func (b *logBuffer) take() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	defer b.text.Reset()
	return b.text.String()
}

type brokenMenu struct{ *pgxpool.Pool }

func (db brokenMenu) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if strings.HasPrefix(sql, "SELECT c.id, c.name, (SELECT count(*) FROM topics") {
		return nil, errors.New("the menu is broken")
	}
	return db.Pool.Query(ctx, sql, args...)
}

func TestMenuOnPages(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	exec(t, pool, `INSERT INTO events (author_id, type, title, place, description, starts_on, ends_on, members_only)
		SELECT id, 'hike', 'Таганай', 'Вокзал', '', '2027-01-01', '2027-01-01', false FROM users WHERE role = 'owner'`)
	pages := []string{"/", "/events/", "/events/1/", "/events/new", "/profile/", "/channels/", "/channels/1/"}
	for _, page := range pages {
		resp, body := p.member.Get(page)
		expectStatus(t, page, resp, http.StatusOK)
		expect(t, page, menu(body), "Склад, Походы")
	}

	var logs logBuffer
	srv := httptest.NewServer(app.New(slog.New(slog.NewTextHandler(&logs, nil)), brokenMenu{pool}, t.TempDir()))
	defer srv.Close()
	b := apptest.NewBrowser(t, srv.URL)
	b.Post("/login/", srv.URL, apptest.Credentials("member", "long password"))
	for _, page := range pages {
		logs.take()
		resp, body := b.Get(page)
		expectStatus(t, page+" without the menu", resp, http.StatusOK)
		expect(t, page+" without the menu", menu(body), "")
		if !strings.Contains(logs.take(), "the menu is broken") {
			t.Errorf("%s: no log record", page)
		}
	}
	logs.take()
	resp, _ := b.Get("/admin/users/")
	expectStatus(t, "admin section for a member", resp, http.StatusNotFound)
	if strings.Contains(logs.take(), "the menu is broken") {
		t.Error("the admin section reads the menu")
	}

	exec(t, pool, "ALTER TABLE channels RENAME TO broken")
	for _, page := range []string{"/channels/", "/channels/1/"} {
		resp, _ := p.member.Get(page)
		expectStatus(t, page+" without a table", resp, http.StatusInternalServerError)
	}
	exec(t, pool, "ALTER TABLE broken RENAME TO channels")
	exec(t, pool, "ALTER TABLE sessions RENAME TO broken")
	resp, _ = p.member.Get("/channels/")
	expectStatus(t, "no sessions", resp, http.StatusInternalServerError)
}

func TestMenuTopicCounts(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Урал", 2)
	addTopic(t, pool, 2, 1, "Алтай", 1)
	addTopic(t, pool, 3, 1, "Без постов", 0)
	_, body := p.member.Get("/")
	expect(t, "counts", texts(menuTopics, menuBlock.FindString(body)), "Склад 0, Походы 2")
	_, body = p.member.Get("/channels/1/")
	expect(t, "topics", texts(topicName, body), "Алтай, Урал")
}
