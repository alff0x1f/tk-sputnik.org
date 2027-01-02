// Package app builds the HTTP handler of the site from its feature packages.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/admin"
	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/avatars"
	"github.com/alff0x1f/tk-sputnik.org/internal/channels"
	"github.com/alff0x1f/tk-sputnik.org/internal/demo"
	"github.com/alff0x1f/tk-sputnik.org/internal/events"
	"github.com/alff0x1f/tk-sputnik.org/internal/home"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/profile"
	"github.com/alff0x1f/tk-sputnik.org/static"
)

const healthTimeout = 2 * time.Second

type DB interface {
	auth.DB
	admin.DB
	channels.DB
	events.DB
	Ping(ctx context.Context) error
}

func New(log *slog.Logger, db DB, mediaDir string) http.Handler {
	router := routegroup.New(http.NewServeMux())
	router.Use(securityHeaders, handleRequests(log))

	router.HandleFunc("GET /healthz", healthz(log, db))
	router.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static.Files)))
	demo.Routes(router)
	avatars.Routes(router, mediaDir)
	media.Routes(router, mediaDir)

	loadUser := auth.LoadUser(log, db)
	loadMenu := channels.LoadMenu(log, db)
	pages := router.With(http.NewCrossOriginProtection().Handler, loadUser, loadMenu)
	home.Routes(pages, log, db)
	profile.Routes(pages)
	auth.Routes(pages, log, db)
	events.Routes(router.With(loadUser, loadMenu), log, db)
	channels.Routes(router.With(loadUser, loadMenu), log, db, mediaDir)
	admin.Routes(router.With(loadUser), log, db)
	// The closed admin section answers in the same way. A different header or cookie would show that it exists.
	router.NotFoundHandler(loadUser(http.HandlerFunc(http.NotFound)).ServeHTTP)

	return router
}

func healthz(log *slog.Logger, db DB) http.HandlerFunc {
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
