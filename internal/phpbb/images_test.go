package phpbb_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

// pictureWeb answers for all domains. A page without a content is an error 404, and a dead domain does not connect.
type pictureWeb struct {
	mu       sync.Mutex
	pages    map[string][]byte
	dead     map[string]bool
	requests []string
	client   *http.Client
}

func startWeb(t *testing.T) *pictureWeb {
	t.Helper()
	web := &pictureWeb{pages: map[string][]byte{}, dead: map[string]bool{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		web.mu.Lock()
		defer web.mu.Unlock()
		web.requests = append(web.requests, r.Host+r.URL.Path)
		content := web.pages[r.Host+r.URL.Path]
		if content == nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(content)
	}))
	t.Cleanup(server.Close)
	web.client = &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, _, _ := net.SplitHostPort(address)
		web.mu.Lock()
		isDead := web.dead[host]
		web.mu.Unlock()
		if isDead {
			return nil, fmt.Errorf("no such host")
		}
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}}}
	return web
}

// takeRequests returns the requests since the last call.
func (w *pictureWeb) takeRequests() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	requests := w.requests
	w.requests = nil
	slices.Sort(requests)
	return strings.Join(requests, " ")
}

func pngImage(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func pngName(content []byte) string { return media.Name(content, "png") }

func (s site) setPost(id int64, source string) {
	s.t.Helper()
	s.exec("UPDATE "+s.copy+".posts SET post_text = $2, bbcode_uid = 'u1' WHERE post_id = $1", id, source)
}

func (s site) download(web *pictureWeb) string {
	s.t.Helper()
	report, err := s.tryDownload(s.t.Context(), web)
	if err != nil {
		s.t.Fatal(err)
	}
	return report
}

func (s site) tryDownload(ctx context.Context, web *pictureWeb) (string, error) {
	var b strings.Builder
	err := phpbb.Images(ctx, s.pool, phpbb.ImagesOptions{Schema: s.copy, FilesDir: s.old, ImagesDir: s.images, Client: web.client}, &b)
	return b.String(), err
}

const imageRows = "SELECT string_agg(address || ' ' || name, E'\\n' ORDER BY address) FROM "

func TestImages(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	s.exec("DROP TABLE " + s.copy + ".images")
	web := startWeb(t)
	good, big, small, local := pngImage(t, 10, 10), pngImage(t, 400, 400), pngImage(t, 20, 20), pngImage(t, 30, 30)
	web.pages["good.example/a.png"] = good
	web.pages["page.example/a.jpg"] = []byte("<html>Удалено</html>")
	web.pages["broken.example/a.png"] = big[:len(big)-20]
	web.pages["big.example/a.png"] = big
	web.pages["small1.example/a.png"] = small
	web.pages["small2.example/a.png"] = small
	web.pages["false.example/a.gif"] = phpbb.FalseImage()
	web.dead["dead.example"] = true
	s.addFile("7_local", local)
	s.exec("INSERT INTO " + s.copy + `.attachments VALUES (77, 100, 0, 0, 'a.png', '7_local', 'png', ''), (78, 100, 0, 0, 'b.png', '../x', 'png', '')`)
	s.setPost(100, "[img:u1]http://good.example/a.png[/img:u1] [quote:u1][img:u1]http://gone.example/a.png[/img:u1][/quote:u1]"+
		"[url=http://big.example/a.png:u1][img:u1]http://small1.example/a.png[/img:u1][/url:u1]"+
		"[img:u1]http://page.example/a.jpg[/img:u1][img:u1]http://forum.example/community/images/mobile.png[/img:u1]")
	s.setPost(101, "[img:u1]http://broken.example/a.png[/img:u1][img:u1]http://dead.example/a.png[/img:u1][img:u1]http://gone.example/a.png[/img:u1]"+
		"[url=http://lost.example/a.png:u1][img:u1]http://small2.example/a.png[/img:u1][/url:u1]")
	s.setPost(102, "[img:u1]http://forum.veloufa.ru/download/file.php?id=77&amp;t=1[/img:u1][img:u1]http://veloufa.ru/forum/download/file.php?id=78[/img:u1]"+
		"[img:u1]http://false.example/a.gif[/img:u1]")
	// Nobody approved this post.
	s.setPost(106, "[img:u1]http://spam.example/a.png[/img:u1]")

	expect(t, "report", s.download(web), `
Картинок: 10, с файлом: 4, без файла: 6. Сохранено сейчас: 4

Без файла:
  http://gone.example/a.png: ответ 404, посты 100, 101
  http://page.example/a.jpg: ответ не картинка, посты 100
  http://broken.example/a.png: картинка повреждена, посты 101
  http://dead.example/a.png: no such host, посты 101
  http://veloufa.ru/forum/download/file.php?id=78: нет файла, посты 102
  http://false.example/a.gif: картинка-заглушка, посты 102
`)
	rows := "http://big.example/a.png " + pngName(big) + "\nhttp://forum.veloufa.ru/download/file.php?id=77&t=1 " + pngName(local) +
		"\nhttp://good.example/a.png " + pngName(good) + "\nhttp://small2.example/a.png " + pngName(small)
	s.expectQuery("rows", imageRows+s.copy+".images", rows)
	expect(t, "requests", web.takeRequests(), "big.example/a.png broken.example/a.png false.example/a.gif gone.example/a.png good.example/a.png "+
		"lost.example/a.png page.example/a.jpg small2.example/a.png")
	for name, content := range map[string][]byte{pngName(big): big, pngName(local): local, pngName(good): good, pngName(small): small} {
		if saved, err := fs.ReadFile(os.DirFS(s.images), name); err != nil || !bytes.Equal(saved, content) {
			t.Errorf("file %s: error %v", name, err)
		}
	}

	// The full picture of the last link opens again, and one file is lost.
	web.pages["lost.example/a.png"] = big
	web.pages["gone.example/a.png"] = big
	if err := os.Remove(filepath.Join(s.images, pngName(good))); err != nil {
		t.Fatal(err)
	}
	report := s.download(web)
	expect(t, "requests of the second run", web.takeRequests(), "broken.example/a.png false.example/a.gif gone.example/a.png good.example/a.png "+
		"lost.example/a.png page.example/a.jpg")
	for _, want := range []string{"с файлом: 5, без файла: 5. Сохранено сейчас: 3\n",
		pngName(big) + ", адресов: 3\n    http://big.example/a.png\n    http://gone.example/a.png\n    http://lost.example/a.png\n"} {
		if !strings.Contains(report, want) {
			t.Errorf("no %q in the report:\n%s", want, report)
		}
	}
	s.expectQuery("rows after the second run", "SELECT count(*) FROM "+s.copy+".images", "6")

	// A file that nobody has any more loses its row.
	delete(web.pages, "good.example/a.png")
	if err := os.Remove(filepath.Join(s.images, pngName(good))); err != nil {
		t.Fatal(err)
	}
	s.download(web)
	s.expectQuery("row of a lost file", "SELECT count(*) FROM "+s.copy+".images WHERE address LIKE '%good%'", "0")

	s.images = t.TempDir()
	if _, err := s.tryDownload(t.Context(), web); err == nil || !strings.Contains(err.Error(), "-images") {
		t.Errorf("wrong directory: error %v", err)
	}
	s.expectQuery("rows after a wrong directory", "SELECT count(*) FROM "+s.copy+".images", "5")
}

func TestImagesOfOldSite(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	web := startWeb(t)
	dir := t.TempDir()
	pictures := map[string][]byte{}
	for i, name := range []string{"wp-content/uploads/2011/07/a b.png", "wp-content/uploads/2012/01/c.png", "forum/files/d.png"} {
		pictures[name] = pngImage(t, 100+i, 90)
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, pictures[name], 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "config.php"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	web.pages["veloufa.ru/new.png"] = pngImage(t, 110, 90)
	s.setPost(100, "[img:u1]http://www.veloufa.ru/wp-content/uploads/2011/07/a%20b.png[/img:u1][img:u1]http://static.veloufa.ru/2012/01/c.png[/img:u1]"+
		"[img:u1]http://veloufa.ru/forum/files/d.png[/img:u1][img:u1]http://veloufa.ru/new.png[/img:u1]"+
		"[img:u1]http://veloufa.ru/config.php[/img:u1][img:u1]http://veloufa.ru/../../x.png[/img:u1][img:u1]http://other.example/forum/files/d.png[/img:u1]")
	var report strings.Builder
	options := phpbb.ImagesOptions{Schema: s.copy, FilesDir: s.old, SiteDir: dir, ImagesDir: s.images, Client: web.client}
	if err := phpbb.Images(t.Context(), s.pool, options, &report); err != nil {
		t.Fatal(err)
	}
	s.expectQuery("rows", imageRows+s.copy+".images WHERE address LIKE '%veloufa.ru%'",
		"http://static.veloufa.ru/2012/01/c.png "+pngName(pictures["wp-content/uploads/2012/01/c.png"])+
			"\nhttp://veloufa.ru/forum/files/d.png "+pngName(pictures["forum/files/d.png"])+
			"\nhttp://veloufa.ru/new.png "+pngName(web.pages["veloufa.ru/new.png"])+
			"\nhttp://www.veloufa.ru/wp-content/uploads/2011/07/a%20b.png "+pngName(pictures["wp-content/uploads/2011/07/a b.png"]))
	requests := web.takeRequests()
	for _, name := range []string{"a b.png", "c.png", "veloufa.ru/forum/files/d.png"} {
		if strings.Contains(requests, name) {
			t.Errorf("a request for the local file %s: %s", name, requests)
		}
	}
	for _, name := range []string{"veloufa.ru/new.png", "veloufa.ru/config.php", "other.example/forum/files/d.png"} {
		if !strings.Contains(requests, name) {
			t.Errorf("no request for %s: %s", name, requests)
		}
	}

	options.SiteDir = filepath.Join(dir, "unknown")
	if err := phpbb.Images(t.Context(), s.pool, options, &report); err == nil || !strings.Contains(err.Error(), "-site") {
		t.Errorf("no directory of the old site: error %v", err)
	}
}

func TestImagesStop(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	web := startWeb(t)
	var source strings.Builder
	for i := range 6 {
		web.pages[fmt.Sprintf("h.example/%d.png", i)] = pngImage(t, 10+i, 10)
		fmt.Fprintf(&source, "[img:u1]http://h.example/%d.png[/img:u1]", i)
	}
	s.setPost(100, source.String())
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	dial := web.client.Transport
	count := 0
	stopping := &pictureWeb{client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		// One request is open when the user stops the command.
		if count++; count == 3 {
			cancel()
		}
		return dial.RoundTrip(r)
	})}}
	if _, err := s.tryDownload(ctx, stopping); err == nil {
		t.Error("a stopped run has no error")
	}
	s.expectQuery("rows after a stop", "SELECT count(*) FROM "+s.copy+".images WHERE address LIKE '%h.example%'", "2")
	web.takeRequests()
	s.download(web)
	expect(t, "requests after a stop", web.takeRequests(), "h.example/2.png h.example/3.png h.example/4.png h.example/5.png")

	s.exec("DROP TABLE " + s.copy + ".avatars")
	if _, err := s.tryDownload(t.Context(), web); err == nil || !strings.Contains(err.Error(), "phpbb-copy") {
		t.Errorf("no copy: error %v", err)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func gifContent(t *testing.T) []byte {
	t.Helper()
	content, err := hex.DecodeString(gifImage)
	if err != nil {
		t.Fatal(err)
	}
	return content
}
