package admin_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

func TestGroups(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	admin := apptest.Register(t, address, "admin")
	apptest.Register(t, address, "Ходок")
	exec(t, pool, "UPDATE users SET role = 'admin' WHERE username = 'admin'")
	name := func(value string) url.Values { return url.Values{"name": {value}} }

	_, body := admin.Get("/admin/groups/")
	expectText(t, "empty list", body, "Групп пока нет.", `href="/admin/groups/" aria-current="page"`, `href="/admin/users/"`)
	resp, body := admin.Post("/admin/groups/", address, name("  Инструкторы "))
	path := resp.URL.Path
	if resp.StatusCode != http.StatusOK || path != "/admin/groups/1/" {
		t.Fatalf("create: status %d at %s", resp.StatusCode, resp.URL)
	}
	expectText(t, "new group", body, "<h1>Инструкторы</h1>", "В группе пока никого нет.", path+"delete")
	resp, _ = owner.Post("/admin/groups/", address, name(strings.Repeat("я", 40)))
	expectPage(t, "a name of 40 characters", resp, "/admin/groups/2/")

	for typed, message := range map[string]string{
		"   ":                   "Введите название",
		strings.Repeat("ю", 41): "Можно не больше 40 символов",
	} {
		for _, target := range []string{"/admin/groups/", path} {
			resp, body = admin.Post(target, address, name(typed))
			expectRejected(t, target+" "+typed, resp, body, "name", message, `value="`+strings.TrimSpace(typed)+`"`)
		}
	}
	resp, body = admin.Post("/admin/groups/", address, name("иНСТРУКТОРЫ"))
	expectRejected(t, "repeated name", resp, body, "name", "Такая группа уже есть", `value="иНСТРУКТОРЫ"`)
	resp, body = admin.Post("/admin/groups/2/", address, name("иНСТРУКТОРЫ"))
	expectRejected(t, "rename to a used name", resp, body, "name", "Такая группа уже есть", `value="иНСТРУКТОРЫ"`)
	resp, body = admin.Post("/admin/groups/", address, name("a\x00b\xff"))
	expectPage(t, "wrong bytes", resp, resp.URL.Path)
	expectText(t, "wrong bytes", body, "<h1>a\uFFFDb\uFFFD</h1>")

	resp, body = admin.Post(path, address, name("инструкторы"))
	expectPage(t, "rename", resp, path)
	expectText(t, "rename", body, "<h1>инструкторы</h1>")

	member := func(value string) url.Values { return url.Values{"username": {value}} }
	for range 2 {
		resp, body = admin.Post(path+"members", address, member(" хОДОК "))
		expectPage(t, "add", resp, path)
		expectText(t, "add", body, `<span class="count">1</span>`, "Убрать: Ходок", path+"members/3/remove")
	}
	_, body = admin.Get("/admin/groups/")
	expectText(t, "list", body, "Участников: 1", "Участников: 0")
	for typed, message := range map[string]string{"Никто": "Такого пользователя нет", "x\x00\xff": "Такого пользователя нет", " ": "Введите никнейм"} {
		resp, body = admin.Post(path+"members", address, member(typed))
		expectRejected(t, "add "+typed, resp, body, "username", message, "Убрать: Ходок")
	}
	_, body = admin.Post(path+"members", address, member("Никто"))
	expectText(t, "unknown nickname", body, `value="Никто"`)
	for range 2 {
		resp, body = admin.Post(path+"members/3/remove", address, nil)
		expectPage(t, "remove", resp, path)
		expectNoText(t, "remove", body, "Ходок")
	}

	for _, target := range []string{"/admin/groups/99/", "/admin/groups/x/", "/admin/groups/99999999999999999999/"} {
		resp, _ = admin.Get(target)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: status %d", target, resp.StatusCode)
		}
		for _, action := range []string{"", "delete", "members", "members/3/remove"} {
			resp, _ = admin.Post(target+action, address, url.Values{"name": {"Новая"}, "username": {"Ходок"}})
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("POST %s%s: status %d", target, action, resp.StatusCode)
			}
		}
	}

	exec(t, pool, "ALTER TABLE group_members RENAME TO broken")
	for _, target := range []string{"/admin/groups/", path} {
		if resp, _ = admin.Get(target); resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("%s without a table: status %d", target, resp.StatusCode)
		}
	}
}

func TestDeleteGroup(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	const path = "/admin/groups/1/"
	owner.Post("/admin/groups/", address, url.Values{"name": {"Инструкторы"}})
	owner.Post(path+"members", address, url.Values{"username": {"owner"}})
	exec(t, pool, `INSERT INTO channels (name, description, position, audience, group_id, hidden_at)
		VALUES ('Походы', '', 1, 'group', 1, NULL), ('Снаряжение', '', 2, 'group', 1, now())`)

	expectKept := func(names ...string) {
		t.Helper()
		_, body := owner.Get(path)
		expectText(t, "group in use", body, names...)
		expectNoText(t, "group in use", body, path+"delete")
		resp, body := owner.Post(path+"delete", address, nil)
		if resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("delete a group in use: status %d", resp.StatusCode)
		}
		expectText(t, "delete a group in use", body, append(names, "Убрать: owner")...)
	}
	expectKept("<li>Походы</li>", "<li>Снаряжение</li>")
	exec(t, pool, "UPDATE channels SET audience = 'all', group_id = NULL WHERE name = 'Походы'")
	expectKept("<li>Снаряжение</li>")
	if got := queryText(t, pool, "SELECT audience FROM channels WHERE name = 'Снаряжение'"); got != "group" {
		t.Errorf("the audience of the channel is %q", got)
	}

	exec(t, pool, "UPDATE channels SET audience = 'members', group_id = NULL")
	resp, _ := owner.Post(path+"delete", address, nil)
	expectPage(t, "delete", resp, "/admin/groups/")
	if got := queryText(t, pool, "SELECT count(*) FROM groups"); got != "0" {
		t.Errorf("%s groups after the deletion", got)
	}
}
