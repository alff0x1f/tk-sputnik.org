// Package home serves the home page.
package home

import (
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
	"github.com/alff0x1f/tk-sputnik.org/internal/events"
)

const upcomingCount = 3

type handler struct {
	log *slog.Logger
	db  events.DB
}

func Routes(router *routegroup.Bundle, log *slog.Logger, db events.DB) {
	router.HandleFunc("GET /{$}", handler{log, db}.show)
}

func (h handler) show(w http.ResponseWriter, r *http.Request) {
	today := clubtime.Today()
	month, err := clubtime.ParseMonth(r.URL.Query().Get("month"), today)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if auth.LoadFailed(r.Context()) {
		serverError(w)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	inMonth, err := events.Between(r.Context(), h.db, user.ID, month, month.AddDate(0, 1, -1))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	upcoming, err := events.Upcoming(r.Context(), h.db, user.ID, today, upcomingCount)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(page(newCalendar(month, today, inMonth), upcoming)).ServeHTTP(w, r)
}

func (h handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "home failed", "error", err)
	serverError(w)
}

func serverError(w http.ResponseWriter) {
	http.Error(w, "Ошибка сервера. Попробуйте позже.", http.StatusInternalServerError)
}
