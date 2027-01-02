// Package demo serves a static snapshot of the club and its sample discussion.
package demo

import (
	"embed"
	"net/http"
	"regexp"
	"strconv"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/static"
)

//go:embed home.html articles.html profile.html member.html topic-*.html
var pages embed.FS

var nickname = regexp.MustCompile(`\{nickname:'([a-z0-9_]+)'`)

func Routes(router *routegroup.Bundle) {
	members := nicknames()
	router.HandleFunc("GET /demo/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, pages, "home.html")
	})
	router.HandleFunc("GET /demo/articles/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, pages, "articles.html")
	})
	router.HandleFunc("GET /demo/profile/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, pages, "profile.html")
	})
	router.HandleFunc("GET /demo/members/{nickname}/{$}", func(w http.ResponseWriter, r *http.Request) {
		if !members[r.PathValue("nickname")] {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, pages, "member.html")
	})
	router.HandleFunc("GET /demo/forum/t/1294/{$}", topic)
}

// nicknames reads the script with the invented people, so that there is only one list of them.
func nicknames() map[string]bool {
	script, err := static.Files.ReadFile("demo/people.js")
	if err != nil {
		panic(err)
	}
	found := map[string]bool{}
	for _, match := range nickname.FindAllSubmatch(script, -1) {
		found[string(match[1])] = true
	}
	return found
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
