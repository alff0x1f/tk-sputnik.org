package profile_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

func TestProfile(t *testing.T) {
	pool, address := apptest.Start(t)
	if resp, body := apptest.NewBrowser(t, address).Get("/profile/"); resp.URL.Path != "/" || !strings.Contains(body, `id="login-open"`) {
		t.Errorf("guest: path %q, want the home page with the login button", resp.URL.Path)
	}

	owner := apptest.Register(t, address, "Первый")
	member := apptest.Register(t, address, "Второй")
	// 19:30 UTC is the next day in Ufa.
	if _, err := pool.Exec(t.Context(), "UPDATE users SET created_at = '2026-12-27 19:30+00'"); err != nil {
		t.Fatal(err)
	}
	const ownerRole, memberRole = "<p>Владелец</p>", "Участник"
	tests := []struct {
		browser  apptest.Browser
		contains []string
		omits    []string
	}{
		{owner, []string{"<h2>Первый</h2>", "28 дек 2026", ownerRole, `href="/admin/"`}, []string{"Второй"}},
		{member, []string{"<h2>Второй</h2>", "28 дек 2026"}, []string{"Первый", ownerRole, memberRole, `href="/admin/"`}},
	}
	for _, tt := range tests {
		resp, body := tt.browser.Get("/profile/")
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status %d", resp.StatusCode)
		}
		for _, text := range tt.contains {
			if !strings.Contains(body, text) {
				t.Errorf("no %q in the page", text)
			}
		}
		for _, text := range tt.omits {
			if strings.Contains(body, text) {
				t.Errorf("unexpected %q in the page", text)
			}
		}
	}

	_, home := member.Get("/")
	for _, text := range []string{`popovertarget="account-menu"`, `href="/profile/"`, `action="/logout/"`} {
		if !strings.Contains(home, text) {
			t.Errorf("no %q in the account menu", text)
		}
	}
}
