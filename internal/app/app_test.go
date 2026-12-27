package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

type fakeDB struct {
	auth.DB
	err error
}

func (db fakeDB) Ping(context.Context) error { return db.err }

func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		dbErr    error
		status   int
		contains string
	}{
		{"home", "/", nil, http.StatusOK, "<h1>Главная</h1>"},
		{"calendar month", "/?month=2027-01", nil, http.StatusOK, "Январь 2027"},
		{"wrong calendar month", "/?month=2027-13", nil, http.StatusNotFound, ""},
		{"demo", "/demo/", nil, http.StatusOK, `data-topic-url="/demo/forum/t/1294/"`},
		{"demo script", "/static/demo/home.js", nil, http.StatusOK, "demoTopic"},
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
			handler := New(slog.New(slog.DiscardHandler), fakeDB{err: tt.dbErr})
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
