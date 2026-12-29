// Package demo serves a static snapshot of the club and its sample discussion.
package demo

import (
	"embed"
	"net/http"
	"strconv"

	"github.com/go-pkgz/routegroup"
)

//go:embed home.html articles.html topic-*.html
var pages embed.FS

func Routes(router *routegroup.Bundle) {
	router.HandleFunc("GET /demo/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, pages, "home.html")
	})
	router.HandleFunc("GET /demo/articles/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, pages, "articles.html")
	})
	router.HandleFunc("GET /demo/forum/t/1294/{$}", topic)
}

func topic(w http.ResponseWriter, r *http.Request) {
	page := r.URL.Query().Get("page")
	if page == "" {
		page = "1"
	}
	n, err := strconv.Atoi(page)
	if err != nil || n < 1 {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, pages, "topic-"+strconv.Itoa(n)+".html")
}
