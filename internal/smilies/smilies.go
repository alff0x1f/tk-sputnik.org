// Package smilies shows the smileys of the old forum.
package smilies

import (
	"fmt"
	"html"
	"image/gif"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/alff0x1f/tk-sputnik.org/static"
)

const (
	directory = "img/smilies"
	extension = ".gif"
)

// sizes has the names of the smileys as keys.
var sizes = sync.OnceValue(func() map[string]string {
	result := map[string]string{}
	files, err := fs.ReadDir(static.Files, directory)
	if err != nil {
		panic(err)
	}
	for _, entry := range files {
		file, err := static.Files.Open(path.Join(directory, entry.Name()))
		if err != nil {
			panic(err)
		}
		config, err := gif.DecodeConfig(file)
		_ = file.Close()
		if err != nil {
			panic(fmt.Errorf("%s: %w", entry.Name(), err))
		}
		result[strings.TrimSuffix(entry.Name(), extension)] = fmt.Sprintf(`width="%d" height="%d"`, config.Width, config.Height)
	}
	return result
})

// Names returns all smileys in the order of the alphabet.
func Names() []string { return slices.Sorted(maps.Keys(sizes())) }

// Code returns the text of a smiley in a message.
func Code(name string) string { return ":" + name + ":" }

// Image returns the HTML of a smiley. The alt is not escaped yet. ok is false for an unknown name.
func Image(name, alt string) (image string, ok bool) {
	size, ok := sizes()[name]
	if !ok {
		return "", false
	}
	return `<img src="` + path.Join("/static", directory, name+extension) + `" alt="` + html.EscapeString(alt) + `" ` + size + ">", true
}
