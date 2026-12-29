package admin_test

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

const channelOrder = "SELECT string_agg(name, ' ' ORDER BY position) FROM channels"

func channelForm(name, description, audience string) url.Values {
	return url.Values{"name": {name}, "description": {description}, "audience": {audience}}
}

func editForm(name, description, audience, oldAudience string) url.Values {
	form := channelForm(name, description, audience)
	form.Set("old_audience", oldAudience)
	return form
}

func TestChannelForm(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	admin := apptest.Register(t, address, "owner")
	const list, add = "/admin/channels/", "/admin/channels/new"
	admin.Post("/admin/groups/", address, url.Values{"name": {"Школа"}})
	admin.Post("/admin/groups/", address, url.Values{"name": {"инструкторы"}})

	_, body := admin.Get(list)
	expectText(t, "empty list", body, "Каналов пока нет.", `href="/admin/channels/" aria-current="page"`, add)
	_, body = admin.Get(add)
	expectText(t, "new form", body, `value="all" selected`, "Владелец и админы видят все каналы")
	if !regexp.MustCompile(`(?s)Все<.*Только участники<.*инструкторы<.*Школа<`).MatchString(body) {
		t.Error("wrong order of the audiences")
	}
	for i, tt := range []struct{ audience, saved, shown string }{
		{"all", "all ", "Все"}, {"members", "members ", "Только участники"}, {"1", "group 1", "Группа «Школа»"},
	} {
		name := fmt.Sprintf("Канал %d <b>", i+1)
		resp, body := admin.Post(add, address, channelForm(" "+name+" ", "Первая\r\nВторая", tt.audience))
		expectPage(t, "create", resp, list)
		expectText(t, "create", body, fmt.Sprintf("Канал %d &lt;b&gt;", i+1), tt.shown)
		if got := queryText(t, pool, "SELECT audience || ' ' || coalesce(group_id::text, '') FROM channels WHERE name = $1 AND position = $2", name, i+1); got != tt.saved {
			t.Errorf("audience %s: saved %q", tt.audience, got)
		}
		_, body = admin.Get(fmt.Sprintf("/admin/channels/%d/edit", i+1))
		expectText(t, "edit form", body, `value="`+tt.audience+`" selected`, ">Первая\nВторая</textarea>")
	}

	admin.Post("/admin/channels/3/hide", address, nil)
	resp, _ := admin.Post("/admin/channels/3/edit", address, editForm("Третий", "", "members", "1"))
	expectPage(t, "edit a hidden channel", resp, list)
	if got := queryText(t, pool, "SELECT name || audience || (hidden_at IS NOT NULL) FROM channels WHERE id = 3"); got != "Третийmemberstrue" {
		t.Errorf("edited channel: %q", got)
	}
	resp, _ = admin.Post("/admin/channels/3/edit", address, editForm("тРЕТИЙ", strings.Repeat("я", 200), "2", "members"))
	expectPage(t, "change the letter case", resp, list)
	resp, _ = admin.Post(add, address, channelForm(strings.Repeat("😀", 40), "", "all"))
	expectPage(t, "a name of 40 characters", resp, list)

	before := queryText(t, pool, channelOrder)
	for _, path := range []string{add, "/admin/channels/1/edit"} {
		long := strings.Repeat("ю", 41)
		resp, body = admin.Post(path, address, editForm(long, strings.Repeat("э", 5000), "2", "all"))
		expectRejected(t, path+" long", resp, body, "name", long, strings.Repeat("э", 5000), `value="2" selected`,
			"Можно не больше 40 символов", "Можно не больше 200 символов", `id="description-error"`)
		resp, body = admin.Post(path, address, editForm("  ", "Текст", "members", "all"))
		expectRejected(t, path+" empty", resp, body, "name", "Введите название", ">Текст</textarea>", `value="members" selected`)
		resp, body = admin.Post(path, address, editForm("ТРЕТИЙ", "Текст", "2", "all"))
		expectRejected(t, path+" repeated", resp, body, "name", "Такой канал уже есть", `value="ТРЕТИЙ"`, ">Текст</textarea>", `value="2" selected`)
		for _, audience := range []string{"99", "", "group", "x\x00\xff"} {
			resp, body = admin.Post(path, address, editForm("Новый", "Текст", audience, "all"))
			expectRejected(t, path+" audience "+audience, resp, body, "audience", `value="Новый"`, ">Текст</textarea>", `value="" selected`)
			expectNoText(t, path+" audience "+audience, body, `value="all" selected`)
		}
	}
	if after := queryText(t, pool, channelOrder); after != before {
		t.Errorf("channels %q after errors, want %q", after, before)
	}
	resp, _ = admin.Post(add, address, channelForm("a\x00b\xff", "c\x00\xff", "all"))
	expectPage(t, "wrong bytes", resp, list)
}

func TestOldChannelForm(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	admin := apptest.Register(t, address, "owner")
	const path = "/admin/channels/1/edit"
	admin.Post("/admin/groups/", address, url.Values{"name": {"Школа"}})
	admin.Post("/admin/channels/new", address, channelForm("Походы", "", "all"))
	_, body := admin.Get(path)
	expectText(t, "form", body, `name="old_audience" value="all"`)
	resp, _ := admin.Post(path, address, editForm("Походы", "", "1", "all"))
	expectPage(t, "close the channel", resp, "/admin/channels/")

	expectChannel := func(name, want string) {
		t.Helper()
		if got := queryText(t, pool, "SELECT audience || ' ' || description FROM channels"); got != want {
			t.Errorf("%s: channel %q, want %q", name, got, want)
		}
	}
	resp, body = admin.Post(path, address, editForm("Походы", "Новое", "all", "all"))
	expectRejected(t, "old form", resp, body, "audience", ">Новое</textarea>", `value="1" selected`, `name="old_audience" value="1"`)
	expectChannel("old form", "group ")
	resp, body = admin.Post(path, address, editForm("Походы", "Новое", "members", "all"))
	expectRejected(t, "old form with a new audience", resp, body, "audience", `value="members" selected`)
	expectChannel("old form with a new audience", "group ")
	resp, _ = admin.Post(path, address, channelForm("Походы", "Новое", "all"))
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("no old audience: status %d", resp.StatusCode)
	}
	expectChannel("no old audience", "group ")
	resp, _ = admin.Post(path, address, editForm("Походы", "Новое", "1", "1"))
	expectPage(t, "second save", resp, "/admin/channels/")
	expectChannel("second save", "group Новое")
}

func TestDefaultMenu(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	admin := apptest.Register(t, address, "owner")
	for _, name := range []string{"Походы", "Склад"} {
		admin.Post("/admin/channels/new", address, channelForm(name, "", "all"))
	}
	admin.Post("/admin/channels/2/hide", address, nil)
	expectSwitches := func(name, body, first, second string) {
		t.Helper()
		expectText(t, name, body, `aria-checked="`+first+`" aria-label="В меню · Походы"`, `aria-checked="`+second+`" aria-label="В меню · Склад"`)
	}
	_, body := admin.Get("/admin/channels/")
	expectSwitches("new channels", body, "false", "false")
	for _, step := range []struct{ id, action, first, second string }{
		{"1", "add", "true", "false"},
		{"1", "add", "true", "false"},
		{"2", "add", "true", "true"},
		{"1", "remove", "false", "true"},
		{"1", "remove", "false", "true"},
	} {
		resp, body := admin.Post("/admin/channels/"+step.id+"/menu", address, url.Values{"action": {step.action}})
		expectPage(t, step.id+" "+step.action, resp, "/admin/channels/")
		expectSwitches(step.id+" "+step.action, body, step.first, step.second)
	}

	_, body = admin.Get("/admin/channels/2/edit")
	expectNoText(t, "form", body, "В меню")
	admin.Post("/admin/channels/2/edit", address, editForm("Снаряжение", "", "members", "all"))
	admin.Post("/admin/channels/2/show", address, nil)
	if got := queryText(t, pool, "SELECT name || in_menu FROM channels WHERE id = 2"); got != "Снаряжениеtrue" {
		t.Errorf("after a save of the form: %q", got)
	}
	for _, form := range []url.Values{nil, {"action": {"x"}}} {
		if resp, _ := admin.Post("/admin/channels/1/menu", address, form); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("form %v: status %d", form, resp.StatusCode)
		}
	}
}

func TestChannelOrder(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	admin := apptest.Register(t, address, "owner")
	for _, name := range []string{"А", "Б", "В", "Г"} {
		admin.Post("/admin/channels/new", address, channelForm(name, "", "all"))
	}
	for _, step := range []struct{ action, order string }{
		{"2/hide", "А Б В Г"},
		{"3/up", "А В Б Г"},
		{"3/up", "В А Б Г"},
		{"3/up", "В А Б Г"},
		{"4/down", "В А Б Г"},
		{"1/down", "В Б А Г"},
		{"2/show", "В Б А Г"},
	} {
		resp, _ := admin.Post("/admin/channels/"+step.action, address, nil)
		expectPage(t, step.action, resp, "/admin/channels/")
		if got := queryText(t, pool, channelOrder); got != step.order {
			t.Errorf("%s: order %q, want %q", step.action, got, step.order)
		}
	}
	for range 2 {
		admin.Post("/admin/channels/2/hide", address, nil)
	}
	_, body := admin.Get("/admin/channels/")
	expectText(t, "list", body, "Скрыт<", "/admin/channels/2/show", "/admin/channels/2/up", "/admin/channels/2/down", "/admin/channels/2/edit")
	expectNoText(t, "list", body, "/admin/channels/2/hide", "/admin/channels/3/up", "/admin/channels/4/down", "/admin/channels/1/show")

	for _, id := range []string{"99", "x"} {
		for _, action := range []string{"edit", "up", "down", "hide", "show", "menu"} {
			if resp, _ := admin.Post("/admin/channels/"+id+"/"+action, address, channelForm("Новый", "", "all")); resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s/%s: status %d", id, action, resp.StatusCode)
			}
		}
	}

	var wait sync.WaitGroup
	for i := range 24 {
		wait.Go(func() {
			path, form := fmt.Sprintf("/admin/channels/%d/%s", i%4+1, []string{"up", "down"}[i/4%2]), url.Values(nil)
			if i%6 == 5 {
				path, form = "/admin/channels/new", channelForm(fmt.Sprintf("Новый%d", i), "", "all")
			}
			if resp, _ := admin.Post(path, address, form); resp.StatusCode != http.StatusOK {
				t.Errorf("%s at the same time: status %d", path, resp.StatusCode)
			}
		})
	}
	wait.Wait()
	if got := queryText(t, pool, "SELECT count(*) || ' ' || count(DISTINCT position) || ' ' || max(position) FROM channels"); got != "8 8 8" {
		t.Errorf("channels, positions and the last position: %s", got)
	}

	exec(t, pool, "ALTER TABLE channels RENAME TO broken")
	if resp, _ := admin.Get("/admin/channels/"); resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("list without a table: status %d", resp.StatusCode)
	}
}
