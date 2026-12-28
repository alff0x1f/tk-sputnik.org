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
	resp, _ := admin.Post("/admin/channels/3/edit", address, channelForm("Третий", "", "members"))
	expectPage(t, "edit a hidden channel", resp, list)
	if got := queryText(t, pool, "SELECT name || audience || (hidden_at IS NOT NULL) FROM channels WHERE id = 3"); got != "Третийmemberstrue" {
		t.Errorf("edited channel: %q", got)
	}
	resp, _ = admin.Post("/admin/channels/3/edit", address, channelForm("тРЕТИЙ", strings.Repeat("я", 200), "2"))
	expectPage(t, "change the letter case", resp, list)
	resp, _ = admin.Post(add, address, channelForm(strings.Repeat("😀", 40), "", "all"))
	expectPage(t, "a name of 40 characters", resp, list)

	before := queryText(t, pool, channelOrder)
	for _, path := range []string{add, "/admin/channels/1/edit"} {
		long := strings.Repeat("ю", 41)
		resp, body = admin.Post(path, address, channelForm(long, strings.Repeat("э", 5000), "2"))
		expectRejected(t, path+" long", resp, body, "name", long, strings.Repeat("э", 5000), `value="2" selected`,
			"Можно не больше 40 символов", "Можно не больше 200 символов", `id="description-error"`)
		resp, body = admin.Post(path, address, channelForm("  ", "Текст", "members"))
		expectRejected(t, path+" empty", resp, body, "name", "Введите название", ">Текст</textarea>", `value="members" selected`)
		resp, body = admin.Post(path, address, channelForm("ТРЕТИЙ", "Текст", "2"))
		expectRejected(t, path+" repeated", resp, body, "name", "Такой канал уже есть", `value="ТРЕТИЙ"`, ">Текст</textarea>", `value="2" selected`)
		for _, audience := range []string{"99", "", "group", "x\x00\xff"} {
			resp, body = admin.Post(path, address, channelForm("Новый", "Текст", audience))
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
		for _, action := range []string{"edit", "up", "down", "hide", "show"} {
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
