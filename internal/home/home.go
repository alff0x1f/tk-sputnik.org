// Package home serves the home page.
package home

import (
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"
)

// A fixed zone does not need the time zone database, which the production image does not have.
var clubZone = time.FixedZone("Asia/Yekaterinburg", 5*60*60)

func Routes(router *routegroup.Bundle) {
	router.HandleFunc("GET /{$}", show)
}

func show(w http.ResponseWriter, r *http.Request) {
	today := time.Now().In(clubZone)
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
