package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeDB struct{ err error }

func (db fakeDB) Ping(context.Context) error { return db.err }

func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		dbErr    error
		status   int
		contains string
	}{
		{"home", "/", nil, http.StatusOK, "Привет, Спутник"},
		{"static file", "/static/css/base.css", nil, http.StatusOK, "body"},
		{"health", "/healthz", nil, http.StatusOK, "ok"},
		{"health without database", "/healthz", errors.New("down"), http.StatusServiceUnavailable, "database unavailable"},
		{"unknown page", "/unknown", nil, http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := New(slog.New(slog.DiscardHandler), fakeDB{tt.dbErr})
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
