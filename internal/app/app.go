// Package app builds the HTTP handler of the site from its feature packages.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/demo"
	"github.com/alff0x1f/tk-sputnik.org/internal/home"
	"github.com/alff0x1f/tk-sputnik.org/static"
)

const healthTimeout = 2 * time.Second

type Pinger interface {
	Ping(ctx context.Context) error
}

func New(log *slog.Logger, db Pinger) http.Handler {
	router := routegroup.New(http.NewServeMux())
	router.Use(securityHeaders, handleRequests(log))

	router.HandleFunc("GET /healthz", healthz(log, db))
	router.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static.Files)))
	home.Routes(router)
	demo.Routes(router)

	return router
}

func healthz(log *slog.Logger, db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			log.ErrorContext(ctx, "health check failed", "error", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok\n"))
	}
}
