package media

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/go-pkgz/routegroup"
)

const (
	articlesPath      = "/article-files/"
	articlesDirectory = "articles"
	forumPath         = "/forum-files/"
	forumDirectory    = "forum"
	postsPath         = "/post-files/"
	postsDirectory    = "posts"
)

var forumExtensions = []string{"doc", "docx", "xls", "xlsx", "ppt", "pdf", "txt", "rar", "zip", "kml", "kmz", "gpx", "plt", "wpt", "avi"}

var (
	imageName       = regexp.MustCompile(`^[0-9a-f]{64}(-\d+)?\.(gif|jpeg|png)$`)
	articleDocument = regexp.MustCompile(`^[0-9a-f]{64}\.(pdf|docx?|km[lz]|gpx)$`)
	forumDocument   = regexp.MustCompile(`^[0-9a-f]{64}\.(` + strings.Join(forumExtensions, "|") + `)$`)
)

// ArticlesDir is the directory of the images and the documents of the articles.
func ArticlesDir(mediaDir string) string { return filepath.Join(mediaDir, articlesDirectory) }

// ArticleURL returns the address of a file from ArticlesDir.
func ArticleURL(name string) string { return articlesPath + name }

// ForumDir is the directory of the photos and the files of the forum.
func ForumDir(mediaDir string) string { return filepath.Join(mediaDir, forumDirectory) }

// ForumURL returns the address of a file from ForumDir.
func ForumURL(name string) string { return forumPath + name }

// PostsDir is the directory of the photos that members add to their topics and comments.
func PostsDir(mediaDir string) string { return filepath.Join(mediaDir, postsDirectory) }

// PostURL returns the address of a file from PostsDir.
func PostURL(name string) string { return postsPath + name }

// IsForumFile is true for the extension of a file that people can download from the forum. It is false for photos.
func IsForumFile(extension string) bool { return slices.Contains(forumExtensions, extension) }

// Routes does not check who asks. Nobody can guess the hash of a file that they did not see.
func Routes(router *routegroup.Bundle, mediaDir string) {
	router.HandleFunc("GET "+articlesPath+"{name}", serve(mediaDir, articlesDirectory, articleDocument))
	router.HandleFunc("GET "+forumPath+"{name}", serve(mediaDir, forumDirectory, forumDocument))
	router.HandleFunc("GET "+postsPath+"{name}", serve(mediaDir, postsDirectory, nil))
}

// serve permits only images if the document is nil.
func serve(mediaDir, directory string, document *regexp.Regexp) http.HandlerFunc {
	files := os.DirFS(mediaDir)
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		isDocument := document != nil && document.MatchString(name)
		if !isDocument && !imageName.MatchString(name) {
			http.NotFound(w, r)
			return
		}
		if isDocument {
			// A document must not run code on this domain.
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment")
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeFileFS(w, r, files, path.Join(directory, name)) //nolint:gosec // the patterns permit no path
	}
}
