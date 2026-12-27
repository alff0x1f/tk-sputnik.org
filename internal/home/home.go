// Package home serves the home page.
package home

import (
	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"
)

func Routes(router *routegroup.Bundle) {
	router.Handle("GET /{$}", templ.Handler(page()))
}
