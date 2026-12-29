package app

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPanicShowsErrorPage(t *testing.T) {
	var logs bytes.Buffer
	handler := handleRequests(slog.New(slog.NewTextHandler(&logs, nil)))(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret detail") }))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/trip", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Что-то сломалось") || strings.Contains(body, "secret") {
		t.Errorf("unexpected body %q", body)
	}
	for _, want := range []string{"secret detail", "msg=request", "status=500"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log does not contain %q: %s", want, logs.String())
		}
	}
}

func TestPanicAfterPartialResponseClosesConnection(t *testing.T) {
	handler := handleRequests(slog.New(slog.DiscardHandler))(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "part")
			_ = http.NewResponseController(w).Flush()
			panic("late")
		}))
	srv := httptest.NewServer(handler)
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if body, err := io.ReadAll(resp.Body); err == nil {
		t.Errorf("expected a broken response, got %q", body)
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	New(slog.New(slog.DiscardHandler), fakeDB{}, t.TempDir()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	for _, name := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy"} {
		if rec.Header().Get(name) == "" {
			t.Errorf("header %s is not set", name)
		}
	}
}

func TestContentSecurityPolicyImages(t *testing.T) {
	rec := httptest.NewRecorder()
	New(slog.New(slog.DiscardHandler), fakeDB{}, t.TempDir()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	for directive := range strings.SplitSeq(rec.Header().Get("Content-Security-Policy"), ";") {
		if sources, ok := strings.CutPrefix(strings.TrimSpace(directive), "img-src "); ok {
			if sources != "'self' blob:" {
				t.Errorf("images are allowed from %q", sources)
			}
			return
		}
	}
	t.Error("the policy has no img-src")
}
