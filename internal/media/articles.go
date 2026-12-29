package media

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"

	"github.com/go-pkgz/routegroup"
)

const (
	articlesPath      = "/article-files/"
	articlesDirectory = "articles"
)

var (
	articleImage    = regexp.MustCompile(`^[0-9a-f]{64}(-\d+)?\.(gif|jpeg|png)$`)
	articleDocument = regexp.MustCompile(`^[0-9a-f]{64}\.(pdf|docx?|km[lz]|gpx)$`)
)

// ArticlesDir is the directory of the images and the documents of the articles.
func ArticlesDir(mediaDir string) string { return filepath.Join(mediaDir, articlesDirectory) }

// ArticleURL returns the address of a file from ArticlesDir.
func ArticleURL(name string) string { return articlesPath + name }

// Routes does not check who asks. Nobody can guess the hash of a file that they did not see.
func Routes(router *routegroup.Bundle, mediaDir string) {
	files := os.DirFS(mediaDir)
	router.HandleFunc("GET "+articlesPath+"{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		isDocument := articleDocument.MatchString(name)
		if !isDocument && !articleImage.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		if isDocument {
			// A document must not run code on this domain.
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment")
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeFileFS(w, r, files, path.Join(articlesDirectory, name)) //nolint:gosec // the patterns permit no path
	})
}
