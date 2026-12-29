package auth_test

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

func expectHome(t *testing.T, b apptest.Browser, want string) {
	t.Helper()
	if resp, body := b.Get("/"); resp.StatusCode != http.StatusOK || !strings.Contains(body, want) {
		t.Errorf("home: status %d, want text %q", resp.StatusCode, want)
	}
}

func TestAccount(t *testing.T) {
	pool, address := apptest.Start(t)
	const guest, member = `id="login-open"`, `<p class="account-name">Горный Турист</p>`

	first := apptest.NewBrowser(t, address)
	expectHome(t, first, guest)
	if resp, body := first.Post("/register/", address, apptest.Credentials(" Горный Турист ", "long password")); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("register: status %d, body %q", resp.StatusCode, body)
	}
	expectHome(t, first, member)

	bot := apptest.Credentials("bot", "long password")
	bot.Set("website", "spam")
	rejected := []struct {
		name, path string
		form       url.Values
		message    string
	}{
		{"taken in another case", "/register/", apptest.Credentials("горный турист", "long password"), "уже занят"},
		{"short password", "/register/", apptest.Credentials("new", "short"), "слишком короткий"},
		{"bad username", "/register/", apptest.Credentials("<b>", "long password"), "можно использовать"},
		{"bot", "/register/", bot, "Не удалось создать"},
		{"wrong password", "/login/", apptest.Credentials("Горный Турист", "wrong password"), "Неверный"},
		{"unknown user", "/login/", apptest.Credentials("nobody", "long password"), "Неверный"},
		{"zero byte in username", "/login/", apptest.Credentials("a\x00b", "long password"), "Неверный"},
		{"invalid UTF-8 in username", "/login/", apptest.Credentials("a\xffb", "long password"), "Неверный"},
		{"empty login", "/login/", nil, "Введите"},
	}
	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			b := apptest.NewBrowser(t, address)
			resp, body := b.Post(tt.path, address, tt.form)
			if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, tt.message) {
				t.Errorf("status %d, body %q", resp.StatusCode, body)
			}
			expectHome(t, b, guest)
		})
	}

	second := apptest.NewBrowser(t, address)
	if resp, _ := second.Post("/login/", "https://evil.example", apptest.Credentials("горный турист", "long password")); resp.StatusCode != http.StatusForbidden {
		t.Errorf("post from another site: status %d, want 403", resp.StatusCode)
	}
	if resp, _ := second.Post("/login/", address, apptest.Credentials("горный турист", "long password")); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("login: status %d", resp.StatusCode)
	}
	expectHome(t, second, member)
	site, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	stolen := apptest.NewBrowser(t, address)
	stolen.Client.Jar.SetCookies(site, second.Client.Jar.Cookies(site))
	expectHome(t, stolen, member)
	if resp, _ := second.Post("/logout/", address, nil); resp.StatusCode != http.StatusOK {
		t.Errorf("logout: status %d", resp.StatusCode)
	}
	expectHome(t, second, guest)
	expectHome(t, stolen, guest)
	expectHome(t, first, member)

	if _, err := pool.Exec(t.Context(), "UPDATE sessions SET expires_at = now() + interval '1 day'"); err != nil {
		t.Fatal(err)
	}
	for _, renewed := range []bool{true, false} {
		resp, _ := first.Get("/")
		if got := len(resp.Cookies) == 1 && resp.Cookies[0].MaxAge > 300*24*60*60; got != renewed {
			t.Errorf("session cookie renewed: %t, want %t", got, renewed)
		}
	}
	var extended bool
	if err := pool.QueryRow(t.Context(), "SELECT expires_at > now() + interval '300 days' FROM sessions").Scan(&extended); err != nil {
		t.Fatal(err)
	}
	if !extended {
		t.Error("the visit did not extend the session in the database")
	}

	if _, err := pool.Exec(t.Context(), "UPDATE sessions SET expires_at = now()"); err != nil {
		t.Fatal(err)
	}
	expectHome(t, first, guest)
}

func TestConcurrentFirstUsers(t *testing.T) {
	pool, address := apptest.Start(t)
	names := []string{"one", "two", "three", "four", "five", "six"}
	var wg sync.WaitGroup
	for _, name := range names {
		b := apptest.NewBrowser(t, address)
		wg.Go(func() {
			resp, body := b.Post("/register/", address, apptest.Credentials(name, "long password"))
			if resp.StatusCode != http.StatusNoContent {
				t.Errorf("register %s: status %d, body %q", name, resp.StatusCode, body)
			}
		})
	}
	wg.Wait()
	var owners, members int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE role = 'owner'), count(*) FILTER (WHERE role = 'member')
		FROM users`).Scan(&owners, &members); err != nil {
		t.Fatal(err)
	}
	if owners != 1 || members != len(names)-1 {
		t.Errorf("%d owners and %d members, want 1 and %d", owners, members, len(names)-1)
	}
}

func TestVisits(t *testing.T) {
	pool, address := apptest.Start(t)
	// The row version changes with each write.
	state := func() (day, version string) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), `SELECT coalesce(visited_on - (now() AT TIME ZONE 'Asia/Yekaterinburg')::date, -999)::text,
			xmin::text FROM users`).Scan(&day, &version); err != nil {
			t.Fatal(err)
		}
		return day, version
	}
	reset := func(value string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), "UPDATE users SET visited_on = "+value); err != nil {
			t.Fatal(err)
		}
	}
	b := apptest.Register(t, address, "tourist")
	if day, _ := state(); day != "0" {
		t.Errorf("registration is not a visit: %s", day)
	}

	for _, before := range []string{"NULL", "visited_on - 1"} {
		reset("current_date")
		reset(before)
		b.Get("/")
		day, version := state()
		if day != "0" {
			t.Errorf("after %s: the visit is not recorded: %s", before, day)
		}
		b.Get("/")
		if _, again := state(); again != version {
			t.Errorf("after %s: the second visit wrote to the database", before)
		}
	}

	reset("NULL")
	guest := apptest.NewBrowser(t, address)
	guest.Post("/login/", address, apptest.Credentials("tourist", "long password"))
	if day, _ := state(); day != "0" {
		t.Errorf("login is not a visit: %s", day)
	}

	reset("NULL")
	if _, err := pool.Exec(t.Context(), "ALTER TABLE users ADD CONSTRAINT no_visits CHECK (visited_on IS NULL)"); err != nil {
		t.Fatal(err)
	}
	expectHome(t, b, `<p class="account-name">tourist</p>`)
}

func TestUserWithoutPassword(t *testing.T) {
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	if _, err := pool.Exec(t.Context(), "INSERT INTO users (username, phpbb_id, email) VALUES ('Старожил', 7, 'secret@example.com')"); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct{ path, password, message string }{
		"login":           {"/login/", "long password", "Неверный никнейм или пароль."},
		"login, no bytes": {"/login/", "\x00", "Неверный никнейм или пароль."},
		"registration":    {"/register/", "long password", "Этот никнейм уже занят."},
	} {
		b := apptest.NewBrowser(t, address)
		resp, body := b.Post(tt.path, address, apptest.Credentials("сТАРОЖИЛ", tt.password))
		if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(body, tt.message) || len(resp.Cookies) != 0 {
			t.Errorf("%s: status %d, body %q", name, resp.StatusCode, body)
		}
	}
	_, body := owner.Get("/admin/users/")
	if strings.Count(body, "Со старого форума") != 1 || strings.Contains(body, "secret@") {
		t.Error("wrong marks in the list of users")
	}
}
