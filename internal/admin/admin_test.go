package admin_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

const adminLink = `href="/admin/"`

func TestAccess(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	admin := apptest.Register(t, address, "admin")
	member := apptest.Register(t, address, "member")
	if _, err := pool.Exec(t.Context(), "UPDATE users SET role = 'admin' WHERE username = 'admin'"); err != nil {
		t.Fatal(err)
	}

	for name, b := range map[string]apptest.Browser{"owner": owner, "admin": admin} {
		if _, body := b.Get("/"); !strings.Contains(body, adminLink) {
			t.Errorf("%s does not see the link to the section", name)
		}
		for _, path := range []string{"/admin", "/admin/"} {
			resp, body := b.Get(path)
			if resp.StatusCode != http.StatusOK || resp.URL.Path != "/admin/users/" {
				t.Errorf("%s opens %s: status %d at %s", name, path, resp.StatusCode, resp.URL)
			}
			if !strings.Contains(body, "На сайт") || strings.Contains(body, "Главная") {
				t.Errorf("%s sees a wrong menu in the section", name)
			}
		}
		if resp, _ := b.Get("/admin/unknown"); resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: unknown page: status %d", name, resp.StatusCode)
		}
		if resp, _ := b.Post("/admin/users/", "https://evil.example", nil); resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: post from another site: status %d", name, resp.StatusCode)
		}
	}

	if _, err := pool.Exec(t.Context(), `WITH g AS (INSERT INTO groups (name) VALUES ('Инструкторы') RETURNING id)
		INSERT INTO group_members SELECT g.id, u.id FROM g, users u WHERE username = 'owner'`); err != nil {
		t.Fatal(err)
	}
	exec(t, pool, "INSERT INTO channels (name, description, position, audience) VALUES ('Походы', '', 1, 'all'), ('Снаряжение', '', 2, 'all')")
	const channels = "SELECT string_agg(name || audience || position || (hidden_at IS NULL) || in_menu, ' ' ORDER BY id) FROM channels"
	channelsBefore := queryText(t, pool, channels)
	paths := []string{"/admin/channels/", "/admin/channels/new", "/admin/channels/1/edit", "/admin/channels/2/up",
		"/admin/channels/1/down", "/admin/channels/1/hide", "/admin/channels/1/show", "/admin/channels/1/menu",
		"/admin", "/admin/", "/admin/users/", "/admin/users/1/role/", "/admin/unknown",
		"/admin/groups/", "/admin/groups/1/", "/admin/groups/1/members", "/admin/groups/1/members/1/remove", "/admin/groups/1/delete"}
	closed := map[string]apptest.Browser{"guest": apptest.NewBrowser(t, address), "member": member}
	for name, b := range closed {
		if _, body := b.Get("/"); strings.Contains(body, "admin/") {
			t.Errorf("%s sees the link to the section", name)
		}
		for _, path := range paths {
			resp, body := b.Get(path)
			expectUnknown(t, b, name+" GET "+path, path, resp, body)
			for _, origin := range []string{address, "https://evil.example"} {
				resp, body := b.Post(path, origin, url.Values{"action": {"add"}, "role": {"admin"}, "name": {"Чужое"}, "username": {"member"}, "audience": {"members"}})
				expectUnknown(t, b, name+" POST "+path+" from "+origin, path, resp, body)
			}
		}
	}

	if got := queryText(t, pool, channels); got != channelsBefore {
		t.Errorf("a person without the right changed the channels: %q", got)
	}
	var groups string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(g.name || ' ' || u.username, ', ')
		FROM groups g LEFT JOIN group_members m ON m.group_id = g.id LEFT JOIN users u ON u.id = m.user_id`).Scan(&groups); err != nil {
		t.Fatal(err)
	}
	if groups != "Инструкторы owner" {
		t.Errorf("a person without the right changed the groups: %q", groups)
	}

	if _, err := pool.Exec(t.Context(), "UPDATE users SET role = 'member' WHERE username = 'admin'"); err != nil {
		t.Fatal(err)
	}
	if resp, _ := admin.Get("/admin/users/"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("former admin: status %d", resp.StatusCode)
	}
	if _, err := pool.Exec(t.Context(), "ALTER TABLE users RENAME COLUMN role TO broken"); err != nil {
		t.Fatal(err)
	}
	if resp, _ := owner.Get("/admin/users/"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("unreadable role: status %d", resp.StatusCode)
	}
}

// expectUnknown checks that the response is the same as for a page that does not exist.
func expectUnknown(t *testing.T, b apptest.Browser, name, path string, got apptest.Response, gotBody string) {
	t.Helper()
	want, wantBody := b.Get("/unknown")
	if got.StatusCode != http.StatusNotFound || gotBody != wantBody || got.URL.Path != path {
		t.Errorf("%s: status %d at %s, body %q", name, got.StatusCode, got.URL, gotBody)
	}
	for _, h := range []http.Header{got.Header, want.Header} {
		h.Del("Date")
	}
	if len(got.Header) != len(want.Header) {
		t.Errorf("%s: headers %v, want %v", name, got.Header, want.Header)
	}
	for key := range want.Header {
		if got.Header.Get(key) != want.Header.Get(key) {
			t.Errorf("%s: header %s is %q, want %q", name, key, got.Header.Get(key), want.Header.Get(key))
		}
	}
}
