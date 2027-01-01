package media_test

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

func encode(t *testing.T, img image.Image, format string) []byte {
	t.Helper()
	var b bytes.Buffer
	var err error
	switch format {
	case "png":
		err = png.Encode(&b, img)
	case "gif":
		err = gif.Encode(&b, img, nil)
	default:
		err = jpeg.Encode(&b, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestPreviews(t *testing.T) {
	t.Parallel()
	hash := strings.Repeat("a", 64)
	for name, tt := range map[string]struct {
		img         image.Image
		format      string
		orientation media.Orientation
		want        media.Image
	}{
		"photo 4:3":       {image.NewGray(image.Rect(0, 0, 1600, 1200)), "jpeg", 1, media.Image{Name: hash + "-320.jpeg", Width: 427, Height: 320}},
		"turned photo":    {image.NewGray(image.Rect(0, 0, 1600, 1200)), "jpeg", 6, media.Image{Name: hash + "-320.jpeg", Width: 320, Height: 427}},
		"small photo":     {image.NewGray(image.Rect(0, 0, 900, 320)), "jpeg", 1, media.Image{Name: hash + ".jpeg", Width: 900, Height: 320}},
		"small turned":    {image.NewGray(image.Rect(0, 0, 640, 200)), "jpeg", 8, media.Image{Name: hash + ".jpeg", Width: 200, Height: 640}},
		"opaque PNG":      {image.NewGray(image.Rect(0, 0, 400, 640)), "png", 1, media.Image{Name: hash + "-320.jpeg", Width: 320, Height: 512}},
		"transparent PNG": {image.NewRGBA(image.Rect(0, 0, 400, 640)), "png", 1, media.Image{Name: hash + "-320.png", Width: 320, Height: 512}},
		"GIF":             {image.NewGray(image.Rect(0, 0, 640, 640)), "gif", 1, media.Image{Name: hash + "-320.gif", Width: 320, Height: 320}},
	} {
		content := encode(t, tt.img, tt.format)
		previews, err := media.Previews(hash+"."+tt.format, content, tt.orientation, media.Thumbnail)
		if err != nil || len(previews) != 1 || previews[0] != tt.want {
			t.Errorf("%s: %v, error %v, want %v", name, previews, err, tt.want)
			continue
		}
		smaller, err := media.Resize(content, tt.want, tt.orientation)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		config, format, err := image.DecodeConfig(bytes.NewReader(smaller))
		if err != nil || config.Width != tt.want.Width || config.Height != tt.want.Height || !strings.HasSuffix(tt.want.Name, "."+format) && previews[0].Name != hash+"."+tt.format {
			t.Errorf("%s: %s %dx%d, error %v", name, format, config.Width, config.Height, err)
		}
	}
}

// withOrientation adds an EXIF segment after the start of a JPEG file.
func withOrientation(content []byte, value byte) []byte {
	segment := []byte("\xff\xe1\x00\x22Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00")
	segment[len(segment)-7] = value
	return append(append([]byte{0xff, 0xd8}, segment...), content[2:]...)
}

func TestOrientation(t *testing.T) {
	t.Parallel()
	// The upper left quarter is white.
	stored := image.NewGray(image.Rect(0, 0, 800, 640))
	for y := range 320 {
		for x := range 400 {
			stored.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	plain := encode(t, stored, "jpeg")
	if got := media.ReadOrientation(plain); got != media.AsStored {
		t.Errorf("no EXIF: %d", got)
	}
	// The value tells where the upper left corner goes.
	for value, corner := range map[byte]string{1: "left top", 2: "right top", 3: "right bottom", 4: "left bottom", 5: "left top", 6: "right top", 7: "right bottom", 8: "left bottom"} {
		content := withOrientation(plain, value)
		orientation := media.ReadOrientation(content)
		if orientation != media.Orientation(value) {
			t.Errorf("orientation %d: read %d", value, orientation)
			continue
		}
		previews, err := media.Previews("a.jpeg", content, orientation, media.Thumbnail)
		if err != nil {
			t.Fatal(err)
		}
		smaller, err := media.Resize(content, previews[0], orientation)
		if err != nil {
			t.Fatal(err)
		}
		img, _, err := image.Decode(bytes.NewReader(smaller))
		if err != nil {
			t.Fatal(err)
		}
		size := img.Bounds().Size()
		if isTall := size.Y > size.X; isTall != (value >= 5) {
			t.Errorf("orientation %d: size %v", value, size)
		}
		for name, point := range map[string]image.Point{"left top": {X: 1, Y: 1}, "right top": {X: 3, Y: 1}, "left bottom": {X: 1, Y: 3}, "right bottom": {X: 3, Y: 3}} {
			r, _, _, _ := img.At(size.X*point.X/4, size.Y*point.Y/4).RGBA()
			if isWhite := r > 0x8000; isWhite != (name == corner) {
				t.Errorf("orientation %d: %s is white: %t", value, name, isWhite)
			}
		}
	}
	for end := range 40 {
		media.ReadOrientation(withOrientation(plain, 6)[:end])
	}
}

func TestVerify(t *testing.T) {
	t.Parallel()
	content := encode(t, image.NewGray(image.Rect(0, 0, 100, 100)), "png")
	if err := media.Verify(content); err != nil {
		t.Error(err)
	}
	if err := media.Verify(content[:len(content)-30]); err == nil {
		t.Error("a damaged image has no error")
	}
}

func TestRoutes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	router := routegroup.New(http.NewServeMux())
	media.Routes(router, dir)
	save := func(directory string, content []byte, extension string) string {
		t.Helper()
		name := media.Name(content, extension)
		if err := media.Save(directory, name, content); err != nil {
			t.Fatal(err)
		}
		return name
	}
	get := func(address string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, nil))
		return w
	}
	photo := encode(t, image.NewGray(image.Rect(0, 0, 2, 2)), "png")
	name := save(media.ForumDir(dir), photo, "png")
	w := get(media.ForumURL(name))
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), photo) || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("Content-Disposition") != "" {
		t.Errorf("photo: status %d, headers %v", w.Code, w.Header())
	}
	for _, extension := range []string{"txt", "gpx", "pdf", "avi"} {
		w := get(media.ForumURL(save(media.ForumDir(dir), []byte("<script>"), extension)))
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/octet-stream" || w.Header().Get("Content-Disposition") != "attachment" {
			t.Errorf("%s: status %d, headers %v", extension, w.Code, w.Header())
		}
	}
	article := save(media.ArticlesDir(dir), []byte("article"), "pdf")
	exe, page := save(media.ForumDir(dir), []byte("MZ"), "exe"), save(media.ForumDir(dir), []byte("x"), "html")
	for _, unknown := range []string{"", "x.png", exe, page, article, strings.Repeat("a", 64) + ".png", "..%2Farticles%2F" + article, name + "%00", name + "/", "a/" + name} {
		if w := get(media.ForumURL(unknown)); w.Code != http.StatusNotFound || strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("%q: status %d, cache %q", unknown, w.Code, w.Header().Get("Cache-Control"))
		}
	}
	if w := get(media.PostURL(save(media.PostsDir(dir), photo, "png"))); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("photo of a post: status %d, headers %v", w.Code, w.Header())
	}
	if w := get(media.PostURL(save(media.PostsDir(dir), photo, "pdf"))); w.Code != http.StatusNotFound {
		t.Errorf("document of a post: status %d", w.Code)
	}
	if media.IsForumFile("exe") || media.IsForumFile("jpg") || !media.IsForumFile("gpx") {
		t.Error("wrong list of extensions")
	}
}
