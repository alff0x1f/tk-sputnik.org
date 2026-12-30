package wordpress

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"golang.org/x/image/draw"
	"golang.org/x/sync/errgroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	// thumbnailSide is the short side, and mediumSide is the long one.
	thumbnailSide = 320
	mediumSide    = 1024
	jpegQuality   = 82
	// minLargeCover is the smallest width of an image that is sharp in the large block of the articles page.
	minLargeCover = 640
)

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
	original      string
	width, height int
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
				l.sources[name] = source{e.name, p.Width, p.Height}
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
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return Photo{}, fmt.Errorf("read %s: %w", name, err)
	}
	thumbnail := min(1, thumbnailSide/float64(min(config.Width, config.Height)))
	medium := min(1, mediumSide/float64(max(config.Width, config.Height)))
	if format == "png" && min(thumbnail, medium) < 1 {
		decoded, err := png.Decode(bytes.NewReader(content))
		if err != nil {
			return Photo{}, fmt.Errorf("read %s: %w", name, err)
		}
		if isOpaque(decoded) {
			format = "jpeg"
		}
	}
	size := func(scale float64, side int) Picture {
		if scale >= 1 {
			return Picture{media.ArticleURL(name), config.Width, config.Height}
		}
		hash, _, _ := strings.Cut(name, ".")
		return Picture{
			media.ArticleURL(fmt.Sprintf("%s-%d.%s", hash, side, format)),
			max(1, int(math.Round(float64(config.Width)*scale))), max(1, int(math.Round(float64(config.Height)*scale))),
		}
	}
	return Photo{media.ArticleURL(name), size(medium, mediumSide), size(thumbnail, thumbnailSide)}, nil
}

func isOpaque(img image.Image) bool {
	o, ok := img.(interface{ Opaque() bool })
	return ok && o.Opaque()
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
				if content, err = resize(content, s.width, s.height, path.Ext(name)); err != nil {
					return fmt.Errorf("resize %s: %w", s.original, err)
				}
			}
			return media.Save(dir, name, content)
		})
	}
	return group.Wait()
}

func resize(content []byte, width, height int, extension string) ([]byte, error) {
	original, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	smaller := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(smaller, smaller.Bounds(), original, original.Bounds(), draw.Src, nil)
	var b bytes.Buffer
	switch extension {
	case ".png":
		err = png.Encode(&b, smaller)
	case ".gif":
		colors := palette.Plan9
		if p, ok := original.(*image.Paletted); ok {
			colors = p.Palette
		}
		result := image.NewPaletted(smaller.Bounds(), colors)
		draw.FloydSteinberg.Draw(result, result.Bounds(), smaller, image.Point{})
		err = gif.Encode(&b, result, nil)
	default:
		err = jpeg.Encode(&b, smaller, &jpeg.Options{Quality: jpegQuality})
	}
	return b.Bytes(), err
}
