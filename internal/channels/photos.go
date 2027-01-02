package channels

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	maxPhotosRequest = 50 << 20
	photosReadTime   = 5 * time.Minute
	maxPhotoSize     = 3 << 20
	maxPhotoSide     = 1600
)

// photo is a file from a message with its preview. They are not saved yet.
type photo struct {
	// id is the name that the browser gave to the photo.
	id                      string
	name                    string
	content, previewContent []byte
	preview                 media.Image
}

func (p photo) html() string {
	return fmt.Sprintf(`<a href="%s"><img src="%s" width="%d" height="%d" alt="Фото" loading="lazy"></a>`,
		media.PostURL(p.name), media.PostURL(p.preview.Name), p.preview.Width, p.preview.Height)
}

func commentPhotos(photos []photo) string {
	var b strings.Builder
	b.WriteString(`<div class="comment-photos">`)
	for _, p := range photos {
		b.WriteString(p.html())
	}
	b.WriteString("</div>")
	return b.String()
}

// readPhotos checks the photos of the form and makes their previews. The form must be read already.
func readPhotos(r *http.Request, count int, limit media.Limit) ([]photo, error) {
	files := r.MultipartForm.File["photo"]
	if len(files) > count {
		return nil, invalid("Слишком много фото. Можно не больше %d.", count)
	}
	photos := make([]photo, len(files))
	// Each photo takes about 20 MB of memory while it is open.
	group, ctx := errgroup.WithContext(r.Context())
	group.SetLimit(min(4, runtime.GOMAXPROCS(0)))
	for i, file := range files {
		group.Go(func() error {
			if err := ctx.Err(); err != nil {
				return err
			}
			var ok bool
			var err error
			if photos[i], ok, err = readPhoto(file, limit); err != nil {
				return fmt.Errorf("read photo: %w", err)
			}
			if !ok {
				return invalid("Фото %d пришло с ошибкой. Уберите его и добавьте снова.", i+1)
			}
			return nil
		})
	}
	return photos, group.Wait()
}

// readPhoto returns ok false for a file that the script of the site never sends.
func readPhoto(file *multipart.FileHeader, limit media.Limit) (p photo, ok bool, err error) {
	if file.Size > maxPhotoSize || !markdown.IsPhotoID(file.Filename) {
		return photo{}, false, nil
	}
	opened, err := file.Open()
	if err != nil {
		return photo{}, false, err
	}
	content, err := io.ReadAll(opened)
	_ = opened.Close()
	if err != nil {
		return photo{}, false, err
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil || format != "jpeg" || max(config.Width, config.Height) > maxPhotoSide || media.Verify(content) != nil {
		return photo{}, false, nil //nolint:nilerr // the person gets a message about the photo
	}
	p = photo{id: file.Filename, name: media.Name(content, format), content: content}
	orientation := media.ReadOrientation(content)
	previews, err := media.Previews(p.name, content, orientation, limit)
	if err != nil {
		return photo{}, false, err
	}
	p.preview = previews[0]
	if p.preview.Name != p.name {
		p.previewContent, err = media.Resize(content, p.preview, orientation)
	}
	return p, err == nil, err
}

func savePhotos(dir string, photos []photo) error {
	for _, p := range photos {
		if err := media.Save(dir, p.name, p.content); err != nil {
			return fmt.Errorf("save photo: %w", err)
		}
		if p.previewContent == nil {
			continue
		}
		if err := media.Save(dir, p.preview.Name, p.previewContent); err != nil {
			return fmt.Errorf("save preview: %w", err)
		}
	}
	return nil
}
