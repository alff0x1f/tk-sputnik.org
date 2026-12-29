// Package avatars keeps, shows and serves the avatars of the users.
package avatars

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	// These formats are permitted.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/go-pkgz/routegroup"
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

// Name returns the file name for an image. It has the hash of the content, so a new image has a new address.
func Name(content []byte) (string, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return "", fmt.Errorf("read image: %w", err)
	}
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:]) + "." + format, nil
}

// Save writes an image with a name from Name. An existing file has the same content and stays.
func Save(mediaDir, name string, content []byte) (err error) {
	dir := filepath.Join(mediaDir, directory)
	target := filepath.Join(dir, name)
	if _, err := os.Stat(target); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	// The rename makes sure that nobody sees a part of the file.
	file, err := os.CreateTemp(dir, ".new-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(file.Name())
		}
	}()
	_, err = file.Write(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), target)
}
