// Package profile serves the page where members see their own account.
package profile

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

func Routes(router *routegroup.Bundle) {
	router.HandleFunc("GET "+auth.ProfilePath+"{$}", show)
}

func show(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.CurrentUser(r.Context())
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	templ.Handler(page(user)).ServeHTTP(w, r)
}
