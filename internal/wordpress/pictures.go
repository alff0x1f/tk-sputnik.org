package wordpress

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"

	"golang.org/x/sync/errgroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

// minLargeCover is the smallest width of an image that is sharp in the large block of the articles page.
const minLargeCover = 640

// articleFile finds the names of the files in the converted text.
var articleFile = regexp.MustCompile(regexp.QuoteMeta(media.ArticleURL("")) + `([0-9a-f]{64}(?:-\d+)?\.\w+)`)

// library has the photos and the documents from the directory of wordpress-copy. The keys are the old addresses.
type library struct {
	dir       string
	photos    map[string]Photo
	documents map[string]string
	// sources has the original of each smaller image.
	sources map[string]source
}

type source struct {
	original string
	preview  media.Image
}

// openLibrary reads the size of each photo. A file that is not in the directory is not in the library.
func openLibrary(ctx context.Context, dir string, files map[string]string) (*library, error) {
	l := library{dir: dir, photos: map[string]Photo{}, documents: map[string]string{}, sources: map[string]source{}}
	type entry struct {
		address, name string
		photo         Photo
		found         bool
	}
	var entries []*entry
	for address, name := range files {
		if hasType(name, documentTypes) {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				l.documents[address] = media.ArticleURL(name)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
			continue
		}
		entries = append(entries, &entry{address: address, name: name})
	}
	group, ctx := workers(ctx)
	for _, e := range entries {
		group.Go(func() error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			photo, err := readPhoto(dir, e.name)
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			e.photo, e.found = photo, err == nil
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.found {
			continue
		}
		l.photos[e.address] = e.photo
		for _, p := range []Picture{e.photo.Medium, e.photo.Thumbnail} {
			if name := path.Base(p.Address); name != e.name {
				l.sources[name] = source{e.name, media.Image{Name: name, Width: p.Width, Height: p.Height}}
			}
		}
	}
	return &l, nil
}

// workers leaves a half of the processors to the site.
func workers(ctx context.Context) (*errgroup.Group, context.Context) {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(max(1, runtime.GOMAXPROCS(0)/2))
	return group, ctx
}

func readPhoto(dir, name string) (Photo, error) {
	content, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // the name is from the table of wordpress-copy
	if err != nil {
		return Photo{}, err
	}
	previews, err := media.Previews(name, content, media.AsStored, media.Medium, media.Thumbnail)
	if err != nil {
		return Photo{}, err
	}
	picture := func(i media.Image) Picture { return Picture{media.ArticleURL(i.Name), i.Width, i.Height} }
	return Photo{media.ArticleURL(name), picture(previews[0]), picture(previews[1])}, nil
}

// save writes the files that the site needs. The files from an earlier import stay.
func (l *library) save(ctx context.Context, dir string, names map[string]bool) error {
	group, ctx := workers(ctx)
	for name := range names {
		group.Go(func() error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if _, err := os.Stat(filepath.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			s, isSmaller := l.sources[name]
			if !isSmaller {
				s.original = name
			}
			content, err := os.ReadFile(filepath.Join(l.dir, s.original)) //nolint:gosec // the name is from the library
			if err != nil {
				return err
			}
			if isSmaller {
				if content, err = media.Resize(content, s.preview, media.AsStored); err != nil {
					return fmt.Errorf("resize %s: %w", s.original, err)
				}
			}
			return media.Save(dir, name, content)
		})
	}
	return group.Wait()
}
