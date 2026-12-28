// Package events serves the calendar of club events.
package events

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

const (
	// Path is the address of the month page.
	Path = "/events/"
	// maxFormSize holds a description of 1000 characters, each of them 12 bytes long in a form, and more.
	maxFormSize = 64 << 10
)

type handler struct {
	log *slog.Logger
	db  DB
}

// Routes registers the section. The router must load the user, but must not check the origin:
// a guest gets 404 for any request that changes data.
func Routes(router *routegroup.Bundle, log *slog.Logger, db DB) {
	h := handler{log, db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+Path+"{$}", h.month)
	mux.HandleFunc("GET "+Path+"new", h.newForm)
	mux.HandleFunc("POST "+Path+"new", h.create)
	mux.HandleFunc("GET "+Path+"{id}/{$}", h.show)

	router.Handle(Path, h.guard(http.NewCrossOriginProtection().Handler(mux)))
}

func (h handler) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.LoadFailed(r.Context()) {
			serverError(w)
			return
		}
		_, member := auth.CurrentUser(r.Context())
		if !member && r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h handler) month(w http.ResponseWriter, r *http.Request) {
	templ.Handler(monthPage()).ServeHTTP(w, r)
}

func (h handler) show(w http.ResponseWriter, r *http.Request) {
	event, ok := h.load(w, r)
	if !ok {
		return
	}
	user, member := auth.CurrentUser(r.Context())
	view := eventView{event: event, member: member, canEdit: event.canEdit(user), today: clubtime.Today()}
	if member {
		var err error
		if view.people, err = listPeople(r.Context(), h.db, event.ID); err != nil {
			h.fail(w, r, err)
			return
		}
	}
	templ.Handler(eventPage(view)).ServeHTTP(w, r)
}

func (h handler) newForm(w http.ResponseWriter, r *http.Request) {
	if _, member := auth.CurrentUser(r.Context()); !member {
		templ.Handler(loginPage()).ServeHTTP(w, r)
		return
	}
	today := clubtime.Today()
	first, err := time.Parse(time.DateOnly, r.URL.Query().Get("date"))
	if err != nil || first.Before(today) {
		first = today
	}
	templ.Handler(newPage(emptyForm(first), today)).ServeHTTP(w, r)
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	today := clubtime.Today()
	f := readForm(r.PostForm)
	event := f.validate(today)
	if len(f.errors) > 0 {
		templ.Handler(newPage(f, today), templ.WithStatus(http.StatusUnprocessableEntity)).ServeHTTP(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	id, err := insertEvent(r.Context(), h.db, user.ID, event)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	http.Redirect(w, r, eventURL(id), http.StatusSeeOther)
}

// load answers the request itself and returns false if the person cannot see the event.
func (h handler) load(w http.ResponseWriter, r *http.Request) (Event, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return Event{}, false
	}
	user, _ := auth.CurrentUser(r.Context())
	event, err := findEvent(r.Context(), h.db, user.ID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return Event{}, false
	}
	if err != nil {
		h.fail(w, r, fmt.Errorf("find event: %w", err))
		return Event{}, false
	}
	return event, true
}

func (h handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "events failed", "error", err)
	serverError(w)
}

func serverError(w http.ResponseWriter) {
	http.Error(w, "Ошибка сервера. Попробуйте позже.", http.StatusInternalServerError)
}

func parseForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не удалось прочитать форму.", http.StatusBadRequest)
		return false
	}
	return true
}

func eventURL(id int64) string { return Path + strconv.FormatInt(id, 10) + "/" }

func monthURL(month time.Time) string { return Path + "?month=" + month.Format(clubtime.MonthFormat) }
