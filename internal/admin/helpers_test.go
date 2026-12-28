package admin_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

func exec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func queryText(t *testing.T, pool *pgxpool.Pool, query string, args ...any) string {
	t.Helper()
	var value string
	if err := pool.QueryRow(t.Context(), "SELECT coalesce(("+query+")::text, '')", args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func expectText(t *testing.T, name, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !strings.Contains(body, text) {
			t.Errorf("%s: no %q", name, text)
		}
	}
}

func expectNoText(t *testing.T, name, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(body, text) {
			t.Errorf("%s: there is %q", name, text)
		}
	}
}

// expectPage checks the answer after a change that worked.
func expectPage(t *testing.T, name string, resp apptest.Response, path string) {
	t.Helper()
	if resp.StatusCode != http.StatusOK || resp.URL.RequestURI() != path {
		t.Errorf("%s: status %d at %s, want %s", name, resp.StatusCode, resp.URL, path)
	}
}

// expectRejected checks a form that opened again with a message near the field.
func expectRejected(t *testing.T, name string, resp apptest.Response, body, field string, texts ...string) {
	t.Helper()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("%s: status %d", name, resp.StatusCode)
	}
	expectText(t, name, body, append(texts, `id="`+field+`-error"`)...)
}
