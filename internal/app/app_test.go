package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeDB struct {
	DB
	err error
}

func (db fakeDB) Ping(context.Context) error { return db.err }

func (db fakeDB) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, db.err }

func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		dbErr    error
		status   int
		contains string
	}{
		{"home without database", "/", errors.New("down"), http.StatusInternalServerError, ""},
		{"events without database", "/events/", errors.New("down"), http.StatusInternalServerError, ""},
		{"demo", "/demo/", nil, http.StatusOK, `data-topic-url="/demo/forum/t/1294/"`},
		{"demo script", "/static/demo/home.js", nil, http.StatusOK, "demoTopic"},
		{"demo comments script", "/static/demo/comments.js", nil, http.StatusOK, "createField"},
		{"demo shared script", "/static/demo/compose.js", nil, http.StatusOK, "shrinkPhoto"},
		{"demo articles", "/demo/articles/", nil, http.StatusOK, `class="cards"`},
		{"demo profile", "/demo/profile/", nil, http.StatusOK, `id="password-form"`},
		{"demo member", "/demo/members/klimov/", nil, http.StatusOK, `id="member"`},
		{"missing demo member", "/demo/members/nobody/", nil, http.StatusNotFound, ""},
		{"demo topic", "/demo/forum/t/1294/", nil, http.StatusOK, `data-page="1"`},
		{"demo last page", "/demo/forum/t/1294/?page=6", nil, http.StatusOK, `data-page="6"`},
		{"missing demo page", "/demo/forum/t/1294/?page=7", nil, http.StatusNotFound, ""},
		{"unknown demo route", "/demo/other", nil, http.StatusNotFound, ""},
		{"static file", "/static/css/base.css", nil, http.StatusOK, "body"},
		{"health", "/healthz", nil, http.StatusOK, "ok"},
		{"health without database", "/healthz", errors.New("down"), http.StatusServiceUnavailable, "database unavailable"},
		{"unknown page", "/unknown", nil, http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := New(slog.New(slog.DiscardHandler), fakeDB{err: tt.dbErr}, t.TempDir())
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != tt.status {
				t.Errorf("status %d, want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.contains)
			}
		})
	}
}

type countingDB struct {
	fakeDB
	queries *int
}

func (db countingDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	*db.queries++
	return nil, errors.New("down")
}

func TestPagesWithoutMenu(t *testing.T) {
	var queries int
	handler := New(slog.New(slog.DiscardHandler), countingDB{queries: &queries}, t.TempDir())
	for _, path := range []string{"/admin/", "/admin/users/", "/static/css/base.css", "/healthz", "/demo/", "/unknown"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		if queries != 0 {
			t.Fatalf("%s reads the menu", path)
		}
	}
}
