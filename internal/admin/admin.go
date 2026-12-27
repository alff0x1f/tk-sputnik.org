// Package admin serves the closed section for the owner and the admins.
package admin

import (
	"log/slog"
	"net/http"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

// Routes puts the whole section behind onlyAdmins. Register new pages on mux, not on router.
// The router must load the user, but must not check the origin: a guest gets 404 for any request.
func Routes(router *routegroup.Bundle, log *slog.Logger, db DB) {
	h := handler{log, db}
	mux := http.NewServeMux()
	toUsers := http.RedirectHandler(usersPath, http.StatusSeeOther)
	mux.Handle("GET /admin", toUsers)
	mux.Handle("GET /admin/{$}", toUsers)
	mux.HandleFunc("GET "+usersPath+"{$}", h.users)
	mux.HandleFunc("POST "+usersPath+"{id}/role/{$}", h.setRole)

	section := onlyAdmins(http.NewCrossOriginProtection().Handler(mux))
	router.Handle("/admin", section)
	router.Handle("/admin/", section)
}

func onlyAdmins(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, ok := auth.CurrentUser(r.Context()); !ok || !user.IsAdmin() {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
