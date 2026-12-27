package auth_test

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/app"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
)

func openDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	admin, err := db.Open(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	pool, err := db.Open(t.Context(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for range 2 {
		if err := db.Migrate(t.Context(), pool); err != nil {
			t.Fatal(err)
		}
	}
	return pool
}

type browser struct {
	t      *testing.T
	client *http.Client
	url    string
}

func newBrowser(t *testing.T, address string) browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return browser{t, &http.Client{Jar: jar}, address}
}

func (b browser) do(req *http.Request) (int, string) {
	b.t.Helper()
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

func (b browser) post(path, origin string, form url.Values) (int, string) {
	b.t.Helper()
	req, err := http.NewRequestWithContext(b.t.Context(), http.MethodPost, b.url+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", origin)
	return b.do(req)
}

func (b browser) expectHome(want string) {
	b.t.Helper()
	req, err := http.NewRequestWithContext(b.t.Context(), http.MethodGet, b.url+"/", nil)
	if err != nil {
		b.t.Fatal(err)
	}
	if status, body := b.do(req); status != http.StatusOK || !strings.Contains(body, want) {
		b.t.Errorf("home: status %d, want text %q", status, want)
	}
}

func credentials(username, password string) url.Values {
	return url.Values{"username": {username}, "password": {password}}
}

func TestAccount(t *testing.T) {
	pool := openDB(t)
	srv := httptest.NewServer(app.New(slog.New(slog.DiscardHandler), pool))
	defer srv.Close()
	const guest, member = `id="login-open"`, `<span class="account-name">Горный Турист</span>`

	first := newBrowser(t, srv.URL)
	first.expectHome(guest)
	if status, body := first.post("/register/", srv.URL, credentials(" Горный Турист ", "long password")); status != http.StatusNoContent {
		t.Fatalf("register: status %d, body %q", status, body)
	}
	first.expectHome(member)

	bot := credentials("bot", "long password")
	bot.Set("website", "spam")
	rejected := []struct {
		name, path string
		form       url.Values
		message    string
	}{
		{"taken in another case", "/register/", credentials("горный турист", "long password"), "уже занят"},
		{"short password", "/register/", credentials("new", "short"), "слишком короткий"},
		{"bad username", "/register/", credentials("<b>", "long password"), "можно использовать"},
		{"bot", "/register/", bot, "Не удалось создать"},
		{"wrong password", "/login/", credentials("Горный Турист", "wrong password"), "Неверный"},
		{"unknown user", "/login/", credentials("nobody", "long password"), "Неверный"},
		{"zero byte in username", "/login/", credentials("a\x00b", "long password"), "Неверный"},
		{"invalid UTF-8 in username", "/login/", credentials("a\xffb", "long password"), "Неверный"},
		{"empty login", "/login/", nil, "Введите"},
	}
	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			b := newBrowser(t, srv.URL)
			status, body := b.post(tt.path, srv.URL, tt.form)
			if status != http.StatusUnprocessableEntity || !strings.Contains(body, tt.message) {
				t.Errorf("status %d, body %q", status, body)
			}
			b.expectHome(guest)
		})
	}

	second := newBrowser(t, srv.URL)
	if status, _ := second.post("/login/", "https://evil.example", credentials("горный турист", "long password")); status != http.StatusForbidden {
		t.Errorf("post from another site: status %d, want 403", status)
	}
	if status, _ := second.post("/login/", srv.URL, credentials("горный турист", "long password")); status != http.StatusNoContent {
		t.Fatalf("login: status %d", status)
	}
	second.expectHome(member)
	address, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	stolen := newBrowser(t, srv.URL)
	stolen.client.Jar.SetCookies(address, second.client.Jar.Cookies(address))
	stolen.expectHome(member)
	if status, _ := second.post("/logout/", srv.URL, nil); status != http.StatusOK {
		t.Errorf("logout: status %d", status)
	}
	second.expectHome(guest)
	stolen.expectHome(guest)
	first.expectHome(member)

	if _, err := pool.Exec(t.Context(), "UPDATE sessions SET expires_at = now() + interval '1 day'"); err != nil {
		t.Fatal(err)
	}
	for _, renewed := range []bool{true, false} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := first.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if got := len(resp.Cookies()) == 1 && resp.Cookies()[0].MaxAge > 300*24*60*60; got != renewed {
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
	first.expectHome(guest)
}
