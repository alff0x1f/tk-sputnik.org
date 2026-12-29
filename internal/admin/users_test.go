package admin_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var nameCell = regexp.MustCompile(`<td class="users-name">\s*([^<]*?)\s*<`)

func names(body string) []string {
	var found []string
	for _, match := range nameCell.FindAllStringSubmatch(body, -1) {
		found = append(found, match[1])
	}
	return found
}

func TestUserList(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	admin := apptest.Register(t, address, "admin")
	for _, query := range []string{
		"UPDATE users SET role = 'admin' WHERE username = 'admin'",
		`INSERT INTO users (username, password_hash, created_at)
			SELECT 'Турист ' || n, '', now() + n * interval '1 second' FROM generate_series(1, 100) n`,
		// 19:30 UTC is the next day in Ufa.
		`INSERT INTO users (username, password_hash, created_at) VALUES ('Гора_1', '', '2026-12-27 19:30+00')`,
	} {
		if _, err := pool.Exec(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}

	pages := []struct {
		query       string
		status      int
		count       int
		first, last string
		contains    string
	}{
		{"", 200, 103, "Турист 100", "Турист 51", "?page=2"},
		{"?page=3", 200, 103, "admin", "Гора_1", "28 дек 2026"},
		{"?page=4", 404, 0, "", "", ""},
		{"?page=0", 404, 0, "", "", ""},
		{"?page=-1", 404, 0, "", "", ""},
		{"?page=x", 404, 0, "", "", ""},
		{"?page=99999999999999999999", 404, 0, "", "", ""},
		{"?page=9223372036854775807", 404, 0, "", "", ""},
		{"?q=" + url.QueryEscape("тУРИСТ") + "&page=2", 200, 100, "Турист 50", "Турист 1", "?q=" + url.QueryEscape("тУРИСТ")},
		{"?q=" + url.QueryEscape(" гора_ "), 200, 1, "Гора_1", "Гора_1", `value="гора_"`},
		{"?q=_", 200, 1, "Гора_1", "Гора_1", ""},
		{"?q=%25", 200, 0, "", "", "Сбросить поиск"},
		{"?q=%00", 200, 0, "", "", "Сбросить поиск"},
		{"?q=%ff", 200, 0, "", "", "Сбросить поиск"},
		{"?q=%25&page=2", 404, 0, "", "", ""},
	}
	for _, tt := range pages {
		t.Run(tt.query, func(t *testing.T) {
			resp, body := admin.Get("/admin/users/" + tt.query)
			if resp.StatusCode != tt.status {
				t.Fatalf("status %d, want %d", resp.StatusCode, tt.status)
			}
			if tt.status != http.StatusOK {
				return
			}
			if !strings.Contains(body, `<span class="count">`+strconv.Itoa(tt.count)+`</span>`) || !strings.Contains(body, tt.contains) {
				t.Errorf("no count %d or text %q", tt.count, tt.contains)
			}
			found := names(body)
			if tt.count == 0 {
				if len(found) != 0 {
					t.Errorf("found %q", found)
				}
				return
			}
			if len(found) == 0 || found[0] != tt.first || found[len(found)-1] != tt.last {
				t.Errorf("found %q, want from %q to %q", found, tt.first, tt.last)
			}
			if strings.Contains(body, "/role/") {
				t.Error("an admin sees the role buttons")
			}
		})
	}

	if _, body := owner.Get("/admin/users/?page=3"); strings.Count(body, "/role/") != 2 {
		t.Error("the owner must see a button for each user except the owner")
	}
}

func TestSetRole(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	member := apptest.Register(t, address, "member")
	apptest.Register(t, address, "other")
	expectRoles := func(want string) {
		t.Helper()
		var roles string
		if err := pool.QueryRow(t.Context(), "SELECT string_agg(role, ' ' ORDER BY id) FROM users").Scan(&roles); err != nil {
			t.Fatal(err)
		}
		if roles != want {
			t.Errorf("roles %q, want %q", roles, want)
		}
	}
	path := func(username string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(t.Context(), "SELECT id::text FROM users WHERE username = $1", username).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return "/admin/users/" + id + "/role/"
	}
	form := func(role string) url.Values { return url.Values{"role": {role}, "q": {"e"}, "page": {"1"}} }

	for range 2 {
		resp, _ := owner.Post(path("member"), address, form("admin"))
		if resp.StatusCode != http.StatusOK || resp.URL.RequestURI() != "/admin/users/?q=e" {
			t.Errorf("status %d at %s", resp.StatusCode, resp.URL)
		}
		expectRoles("owner admin member")
	}
	if resp, _ := member.Get("/admin/users/"); resp.StatusCode != http.StatusOK {
		t.Errorf("new admin: status %d", resp.StatusCode)
	}

	for _, target := range []string{"owner", "member", "other"} {
		for _, role := range []string{"admin", "member", "owner"} {
			if resp, _ := member.Post(path(target), address, form(role)); resp.StatusCode != http.StatusNotFound {
				t.Errorf("admin sets %s to %s: status %d", target, role, resp.StatusCode)
			}
		}
	}
	for _, role := range []string{"admin", "member"} {
		if resp, _ := owner.Post(path("owner"), address, form(role)); resp.StatusCode != http.StatusOK {
			t.Errorf("owner sets own role to %s: status %d", role, resp.StatusCode)
		}
	}
	for _, role := range []string{"owner", "", "king"} {
		if resp, _ := owner.Post(path("other"), address, form(role)); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("owner sets role %q: status %d", role, resp.StatusCode)
		}
	}
	if resp, _ := owner.Post("/admin/users/999999/role/", address, form("admin")); resp.StatusCode != http.StatusOK {
		t.Errorf("unknown user: status %d", resp.StatusCode)
	}
	expectRoles("owner admin member")

	owner.Post(path("member"), address, form("member"))
	expectRoles("owner member member")
	if resp, _ := member.Get("/admin/users/"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("former admin: status %d", resp.StatusCode)
	}
}
