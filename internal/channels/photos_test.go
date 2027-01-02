package channels_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var postPhoto = regexp.MustCompile(`<a href="(/post-files/[0-9a-f]{64}\.jpeg)"><img src="(/post-files/[0-9a-f]{64}[-0-9]*\.jpeg)" width="(\d+)" height="(\d+)"`)

// newPhoto makes different content for each number.
func newPhoto(t *testing.T, number, width, height int) apptest.Photo {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, width, height))
	for i := range 64 {
		if number>>i&1 == 1 {
			for x := range 8 {
				img.SetGray(8*(i%8)+x, 8*(i/8), color.Gray{Y: 255})
			}
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return apptest.Photo{ID: fmt.Sprintf("%032x", number), Content: b.Bytes()}
}

func photoText(p apptest.Photo) string { return "![](photo:" + p.ID + ")" }

func countFiles(t *testing.T, mediaDir string) int {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(mediaDir, "posts", "*"))
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

func TestTopicPhotos(t *testing.T) {
	t.Parallel()
	mediaDir := t.TempDir()
	pool, _, p := startWithMedia(t, mediaDir)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "channel": "1", "title": "Фото"}
	var text strings.Builder
	var photos []apptest.Photo
	for i := range 50 {
		photos = append(photos, newPhoto(t, i+1, 80, 100))
		text.WriteString(photoText(photos[i]) + "\n\n")
	}
	photos[0] = newPhoto(t, 1, 1600, 1200)
	form["text"] = text.String()
	resp, body := p.member.Send("/topics/new?photos", form, photos...)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d, %s", resp.StatusCode, body)
	}
	_, body = p.member.Get(resp.Header.Get("Location"))
	shown := postPhoto.FindAllStringSubmatch(body, -1)
	if len(shown) != 50 || shown[0][3] != "1024" || shown[0][4] != "768" || shown[0][1] == shown[0][2] || shown[1][1] != shown[1][2] {
		t.Fatalf("%d photos, the first are %q", len(shown), shown[:min(2, len(shown))])
	}
	large, content := p.guest.Get(shown[0][1])
	if large.StatusCode != http.StatusOK || content != string(photos[0].Content) {
		t.Errorf("large photo: status %d, %d bytes", large.StatusCode, len(content))
	}
	_, content = p.guest.Get(shown[0][2])
	if config, _, err := image.DecodeConfig(strings.NewReader(content)); err != nil || config.Width != 1024 {
		t.Errorf("preview: %v, error %v", config, err)
	}
	expect(t, "excerpt", value(t, pool, "SELECT excerpt FROM posts"), "Фото")
	if got := countFiles(t, mediaDir); got != 51 {
		t.Errorf("%d files, want 51", got)
	}

	// The text does not use the second photo.
	form = fields(form, "key", "key-00000001", "text", "Одно "+photoText(newPhoto(t, 60, 80, 100)))
	resp, _ = p.member.Send("/topics/new?photos", form, newPhoto(t, 60, 80, 100), newPhoto(t, 61, 80, 100))
	expectStatus(t, "unused photo", resp, http.StatusCreated)
	expect(t, "excerpt with text", value(t, pool, "SELECT excerpt FROM posts ORDER BY id DESC LIMIT 1"), "Одно")
	if got := countFiles(t, mediaDir); got != 52 {
		t.Errorf("%d files, want 52", got)
	}
}

func TestCommentPhotos(t *testing.T) {
	t.Parallel()
	mediaDir := t.TempDir()
	pool, _, p := startWithMedia(t, mediaDir)
	addTopic(t, pool, 1, 1, "Тема", 2)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "text": "\u200b"}
	var photos []apptest.Photo
	for i := range 10 {
		photos = append(photos, newPhoto(t, i+1, 640, 800))
	}
	resp, body := p.member.Send("/topics/1/comments?photos", form, photos...)
	expectStatus(t, "only photos", resp, http.StatusCreated)
	shown := postPhoto.FindAllStringSubmatch(body, -1)
	if len(shown) != 10 || shown[0][3] != "320" || shown[0][4] != "400" {
		t.Errorf("%d photos in %s", len(shown), body)
	}
	expect(t, "message", value(t, pool, "SELECT source || '|' || excerpt FROM posts ORDER BY id DESC LIMIT 1"), "|Фото")
	_, again := p.member.Send("/topics/1/comments?photos", form, photos...)
	if again != body {
		t.Errorf("the second answer is different: %s", again)
	}
	_, list := p.member.Get("/topics/")
	if !strings.Contains(list, "Фото") {
		t.Error("the list does not show «Фото»")
	}
	resp, body = p.member.Send("/topics/1/comments?photos", fields(form, "key", "key-00000001", "text", "Вид"), photos[0])
	expectStatus(t, "text and a photo", resp, http.StatusCreated)
	if !strings.Contains(body, `<p>Вид</p><div class="comment-photos"><a href="/post-files/`) {
		t.Errorf("the photo is not below the text: %s", body)
	}
}

func TestPhotoRejections(t *testing.T) {
	t.Parallel()
	mediaDir := t.TempDir()
	pool, _, p := startWithMedia(t, mediaDir)
	addTopic(t, pool, 1, 1, "Тема", 1)
	addTopic(t, pool, 2, 1, "Закрытая", 1)
	exec(t, pool, "UPDATE topics SET closed = true WHERE id = 2")
	member := userID(t, pool, "member")
	good := newPhoto(t, 1, 80, 100)
	comment := map[string]string{"user": member, "key": "key-00000000", "text": "Текст"}
	topic := fields(comment, "channel", "1", "title", "Тема", "text", "Текст "+photoText(good))
	changed := func(content []byte) []apptest.Photo {
		return []apptest.Photo{good, {ID: strings.Repeat("a", 32), Content: content}}
	}
	many := func(count int) []apptest.Photo {
		var photos []apptest.Photo
		for range count {
			photos = append(photos, good)
		}
		return photos
	}
	var other bytes.Buffer
	if err := png.Encode(&other, image.NewGray(image.Rect(0, 0, 80, 80))); err != nil {
		t.Fatal(err)
	}
	heavy := append(bytes.Clone(good.Content), make([]byte, 3<<20)...)
	for _, tt := range []struct {
		name, address string
		form          map[string]string
		photos        []apptest.Photo
		status        int
		text          string
	}{
		{"damaged photo", "/topics/1/comments", comment, changed(good.Content[:len(good.Content)-40]), 422, "Фото 2 пришло с ошибкой"},
		{"PNG", "/topics/1/comments", comment, changed(other.Bytes()), 422, "Фото 2"},
		{"not an image", "/topics/1/comments", comment, changed([]byte("<script>")), 422, "Фото 2"},
		{"large photo", "/topics/1/comments", comment, changed(newPhoto(t, 1, 1601, 80).Content), 422, "Фото 2"},
		{"heavy photo", "/topics/1/comments", comment, changed(heavy), 422, "Фото 2"},
		{"wrong ID", "/topics/1/comments", comment, []apptest.Photo{{ID: `"><b>`, Content: good.Content}}, 422, "Фото 1"},
		{"one photo too many", "/topics/1/comments", comment, many(11), 422, "не больше 10"},
		{"closed topic", "/topics/2/comments", comment, many(1), 409, "Тема закрыта"},
		{"hidden channel", "/topics/new", fields(topic, "channel", "3"), many(1), 404, ""},
		{"damaged photo in a topic", "/topics/new", topic, changed([]byte("x")), 422, "Фото 2"},
		{"photo that did not come", "/topics/new", fields(topic, "text", "![](photo:"+strings.Repeat("b", 32)+")"), many(1), 422, "Часть фото не пришла"},
		{"one photo too many in a topic", "/topics/new", topic, many(51), 422, "не больше 50"},
	} {
		resp, body := p.member.Send(tt.address+"?photos", tt.form, tt.photos...)
		expectStatus(t, tt.name, resp, tt.status)
		if !strings.Contains(body, tt.text) {
			t.Errorf("%s: %q does not contain %q", tt.name, body, tt.text)
		}
	}
	expect(t, "messages", value(t, pool, "SELECT count(*)::text FROM posts"), "2")
	expect(t, "topics", value(t, pool, "SELECT count(*)::text FROM topics"), "2")
	if _, err := os.Stat(filepath.Join(mediaDir, "posts")); !os.IsNotExist(err) {
		t.Errorf("the directory of the photos exists, error %v", err)
	}
}

// Not parallel, because the place of the temporary files is the same for the full process.
func TestTemporaryPhotos(t *testing.T) {
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	img := image.NewGray(image.Rect(0, 0, 1600, 1200))
	for i := range img.Pix {
		img.Pix[i] = byte(i * i >> 3 & 0xff)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	if b.Len() < 1<<20 {
		t.Fatalf("the photo has %d bytes, and it can stay in memory", b.Len())
	}
	photo := apptest.Photo{ID: fmt.Sprintf("%032x", 1), Content: b.Bytes()}
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "channel": "1", "title": "Тема", "text": photoText(photo)}
	for _, c := range []struct {
		name, path string
		form       map[string]string
		status     int
	}{
		{"topic", "/topics/new", form, http.StatusCreated},
		{"comment", "/topics/1/comments", fields(form, "key", "key-00000001"), http.StatusCreated},
		{"wrong comment", "/topics/1/comments", fields(form, "key", "wrong"), http.StatusBadRequest},
		{"preview", "/topics/new/preview", form, http.StatusOK},
	} {
		resp, _ := p.member.Send(c.path+"?photos", c.form, photo)
		expectStatus(t, c.name, resp, c.status)
		files, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) > 0 {
			t.Errorf("%s: %d temporary files stay", c.name, len(files))
		}
	}
}
