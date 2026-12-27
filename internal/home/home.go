// Package home serves the home page.
package home

import (
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

func Routes(router *routegroup.Bundle) {
	router.HandleFunc("GET /{$}", show)
}

func show(w http.ResponseWriter, r *http.Request) {
	today := clubtime.Now()
	month := today
	if value := r.URL.Query().Get("month"); value != "" {
		var err error
		if month, err = time.Parse(monthFormat, value); err != nil {
			http.NotFound(w, r)
			return
		}
	}
	templ.Handler(page(newCalendar(month, today))).ServeHTTP(w, r)
}
