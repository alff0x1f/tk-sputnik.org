// Package apptest runs the site on a temporary database schema for tests.
package apptest

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"mime/multipart"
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

// OpenEmptyDB returns a pool on a new schema without tables.
func OpenEmptyDB(t *testing.T) *pgxpool.Pool {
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
	return pool
}

// Start serves the site from a migrated database without users.
func Start(t *testing.T) (*pgxpool.Pool, string) {
	t.Helper()
	return StartWithMedia(t, t.TempDir())
}

// StartWithMedia is Start with a known directory for the files that people add.
func StartWithMedia(t *testing.T, mediaDir string) (*pgxpool.Pool, string) {
	t.Helper()
	pool := OpenEmptyDB(t)
	for range 2 {
		if err := db.Migrate(t.Context(), pool); err != nil {
			t.Fatal(err)
		}
	}
	srv := httptest.NewServer(app.New(slog.New(slog.DiscardHandler), pool, mediaDir))
	t.Cleanup(srv.Close)
	return pool, srv.URL
}

// Response is the answer after all redirects.
type Response struct {
	StatusCode int
	Header     http.Header
	Cookies    []*http.Cookie
	URL        *url.URL
}

// Browser keeps cookies and follows redirects.
type Browser struct {
	t      *testing.T
	Client *http.Client
	URL    string
}

func NewBrowser(t *testing.T, address string) Browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return Browser{t, &http.Client{Jar: jar}, address}
}

// Register creates an account and returns its browser, already logged in.
func Register(t *testing.T, address, username string) Browser {
	t.Helper()
	b := NewBrowser(t, address)
	if resp, body := b.Post("/register/", address, Credentials(username, "long password")); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("register %s: status %d, body %q", username, resp.StatusCode, body)
	}
	return b
}

func Credentials(username, password string) url.Values {
	return url.Values{"username": {username}, "password": {password}}
}

func (b Browser) Get(path string) (Response, string) {
	b.t.Helper()
	return b.do(http.MethodGet, path, "", "", nil)
}

func (b Browser) Post(path, origin string, form url.Values) (Response, string) {
	b.t.Helper()
	return b.do(http.MethodPost, path, origin, "application/x-www-form-urlencoded", strings.NewReader(form.Encode()))
}

// Photo is a file in a form.
type Photo struct {
	ID      string
	Content []byte
}

// Send posts a form in the same way as the scripts of the site.
func (b Browser) Send(path string, fields map[string]string, photos ...Photo) (Response, string) {
	b.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			b.t.Fatal(err)
		}
	}
	for _, photo := range photos {
		part, err := form.CreateFormFile("photo", photo.ID)
		if err != nil {
			b.t.Fatal(err)
		}
		if _, err := part.Write(photo.Content); err != nil {
			b.t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		b.t.Fatal(err)
	}
	return b.do(http.MethodPost, path, b.URL, form.FormDataContentType(), &body)
}

func (b Browser) do(method, path, origin, contentType string, content io.Reader) (Response, string) {
	b.t.Helper()
	req, err := http.NewRequestWithContext(b.t.Context(), method, b.URL+path, content)
	if err != nil {
		b.t.Fatal(err)
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Origin", origin)
	}
	resp, err := b.Client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return Response{resp.StatusCode, resp.Header, resp.Cookies(), resp.Request.URL}, string(body)
}
