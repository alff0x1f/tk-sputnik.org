package app

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
)

// Everything comes from this site. Scripts and styles inside the page are blocked too.
// The blob: images are photos that the visitor adds to a text before it is sent.
const contentSecurityPolicy = "default-src 'self'; img-src 'self' blob:; object-src 'none'; base-uri 'none'; " +
	"form-action 'self'; frame-ancestors 'none'"

// The page is plain text and not a template, so it works when the templates are the cause of the panic.
const errorPage = `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Ошибка сервера</title>
<link rel="stylesheet" href="/static/css/tokens.css">
<link rel="stylesheet" href="/static/css/base.css">
</head>
<body>
<main class="message">
<h1>Что-то сломалось</h1>
<p>Ошибка на нашей стороне. Попробуйте обновить страницу чуть позже.</p>
<p><a href="/">На главную</a></p>
</main>
</body>
</html>
`

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the original writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// handleRequests logs each request and answers a panic with the error page.
func handleRequests(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w}
			aborted := serveRecovered(log, next, sw, r)
			if sw.status == 0 && !aborted {
				sw.status = http.StatusOK
			}
			log.InfoContext(r.Context(), "request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.status,
				"aborted", aborted,
				"duration_ms", time.Since(start).Milliseconds(),
			)
			if aborted {
				panic(http.ErrAbortHandler)
			}
		})
	}
}

// serveRecovered reports true when the connection must be closed, because a part of the response is already sent.
func serveRecovered(log *slog.Logger, next http.Handler, w *statusWriter, r *http.Request) (aborted bool) {
	defer func() {
		rec := recover()
		if rec == nil {
			return
		}
		if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
			aborted = true
			return
		}
		log.ErrorContext(r.Context(), "panic", "error", rec, "path", r.URL.Path, "stack", string(debug.Stack()))
		if w.status != 0 {
			aborted = true
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, errorPage)
	}()
	next.ServeHTTP(w, r)
	return false
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}
