// Package avatars keeps, shows and serves the avatars of the users.
package avatars

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	path      = "/avatars/"
	directory = "avatars"
)

var namePattern = regexp.MustCompile(`^[0-9a-f]{64}\.(gif|jpeg|png)$`)

// Routes does not check who asks. Nobody can guess the hash of an image that they did not see.
func Routes(router *routegroup.Bundle, mediaDir string) {
	files := os.DirFS(mediaDir)
	router.HandleFunc("GET "+path+"{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !namePattern.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeFileFS(w, r, files, directory+"/"+name) //nolint:gosec // namePattern permits no path
	})
}

// Name returns the file name for an image. A new image has a new address.
func Name(content []byte) (string, error) { return media.ImageName(content) }

// Save writes an image with a name from Name.
func Save(mediaDir, name string, content []byte) error {
	return media.Save(filepath.Join(mediaDir, directory), name, content)
}
