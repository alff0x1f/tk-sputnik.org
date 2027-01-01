package phpbb

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const onePixel = "47494638396101000100800000000000ffffff21f90401000000002c00000000010001000002024401003b"

// The false image of the tests is only in the test binary.
func init() { falseImages = append(falseImages, FalseImageHash) }

// FalseImageHash is the hash of the image from FalseImage.
var FalseImageHash = strings.TrimSuffix(mustName(FalseImage()), ".gif")

func TestPictureAddresses(t *testing.T) {
	t.Parallel()
	const (
		tag    = "http://i.example/small.jpg"
		yandex = "http://img-fotki.yandex.ru/get/1/a.0/0_1_b"
		old    = "http://forum.veloufa.ru/download/file.php?id="
	)
	img := func(address string) string { return "[img:u1]" + address + "[/img:u1]" }
	link := func(address, content string) string { return "[url=" + address + ":u1]" + content + "[/url:u1]" }
	for name, tt := range map[string]struct {
		source string
		want   []string
		// hasLink is true if the link of the author stays.
		hasLink bool
	}{
		"tag":                       {img(" " + tag + "\n"), []string{tag}, false},
		"quote":                     {"[quote:u1]" + img(tag) + "[/quote:u1]", []string{tag}, false},
		"HTML":                      {`<a href="http://i.example/big.PNG"><img src="` + tag + `" /></a>`, []string{"http://i.example/big.PNG", tag}, false},
		"full picture":              {link("http://i.example/big.jpg?x=1", "[b:u1]"+img(tag)+"[/b:u1] текст"), []string{"http://i.example/big.jpg?x=1", tag}, false},
		"the same address":          {link("http://i.example/x", img("http://i.example/x")), []string{"http://i.example/x"}, false},
		"radikal page":              {link("http://radikal.ru/F/s1.radikal.ru/i1/a.jpg.html", img(tag)), []string{"http://s1.radikal.ru/i1/a.jpg", tag}, false},
		"radikal page without html": {link("http://www.radikal.ru/F/s1.radikal.ru/i1/a.jpg", img(tag)), []string{"http://s1.radikal.ru/i1/a.jpg", tag}, false},
		"page of a picture host":    {link("http://fotki.yandex.ru/users/a/view/1/", img(tag)), []string{tag}, false},
		"other page":                {link("http://katushkin.ru/rides/1", img(tag)), []string{tag}, true},
		"similar host":              {link("http://notradikal.ru/x", img(tag)), []string{tag}, true},
		"two pictures and a file":   {link("http://i.example/big.jpg", img(tag)+img("http://i.example/b.jpg")), []string{tag, "http://i.example/b.jpg"}, true},
		"two pictures and a host":   {link("http://savepic.ru/1.htm", img(tag)+img("http://i.example/b.jpg")), []string{tag, "http://i.example/b.jpg"}, false},
		"Yandex":                    {img(yandex + "_XL"), []string{yandex + "_orig", yandex + "_XL"}, false},
		"Yandex with an extension":  {img(yandex + "_M.jpg"), []string{yandex + "_orig", yandex + "_M.jpg"}, false},
		"Yandex original":           {img(yandex + "_orig"), []string{yandex + "_orig"}, false},
		"Yandex link":               {link(yandex+"_XXXL.jpg", img(yandex+"_S")), []string{yandex + "_orig", yandex + "_XXXL.jpg", yandex + "_S"}, false},
		"attachment":                {link(old+"1&amp;mode=view", img(old+"1&amp;t=1")), []string{old + "1&mode=view", old + "1&t=1"}, false},
		"other attachment":          {link(old+"2", img(old+"1&amp;t=1")), []string{old + "1&t=1"}, true},
		"icon of a phone":           {img("http://a.example/community/images/mobile.png"), nil, false},
		"no scheme":                 {img("a.jpg"), nil, false},
		"link to a picture":         {link("http://i.example/big.jpg", "текст"), nil, true},
	} {
		root, _ := parse(tt.source, "u1")
		var got []string
		for _, n := range picturesIn(root) {
			got = append(got, n.addresses...)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
		if hasLink := slices.ContainsFunc(root.children, func(n *node) bool { return n.tag == "url" }); hasLink != tt.hasLink {
			t.Errorf("%s: link %t, want %t", name, hasLink, tt.hasLink)
		}
	}
}

func TestForumFile(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]int64{
		"http://forum.veloufa.ru/download/file.php?id=12&t=1":                12,
		"http://www.veloufa.ru/forum/download/file.php?id=12&amp;t=1":        12,
		"https://VELOUFA.ru/forum/download/file.php?style=4&id=12&mode=view": 12,
		"http://forum.velochel.ru/download/file.php?id=12":                   0,
		"http://forum.veloufa.ru/download/file.php?avatar=12.jpg":            0,
		"http://www.veloufa.ru/wp-content/uploads/a.jpg":                     0,
	} {
		if id, ok := forumFile(address); id != want || ok != (want != 0) {
			t.Errorf("%s: %d %t, want %d", address, id, ok, want)
		}
	}
}

// fakeWeb is the internet of a test. An answer can be a code, a redirect or an error.
type fakeWeb struct {
	answer func(r *http.Request) (code int, location string, err error)

	mu               sync.Mutex
	open             map[string]int
	most             int
	starts           map[string][]time.Time
	hasTwoAtSameTime bool
}

func (w *fakeWeb) RoundTrip(r *http.Request) (*http.Response, error) {
	host := r.URL.Hostname()
	w.mu.Lock()
	if w.open == nil {
		w.open, w.starts = map[string]int{}, map[string][]time.Time{}
	}
	w.open[host]++
	w.starts[host] = append(w.starts[host], time.Now())
	count := 0
	for _, n := range w.open {
		count += n
	}
	w.most = max(w.most, count)
	w.hasTwoAtSameTime = w.hasTwoAtSameTime || w.open[host] > 1
	w.mu.Unlock()
	code, location, err := w.answer(r)
	w.mu.Lock()
	w.open[host]--
	w.mu.Unlock()
	if err != nil {
		return nil, err
	}
	content, _ := hex.DecodeString(onePixel)
	header := http.Header{}
	if location != "" {
		header.Set("Location", location)
	}
	return &http.Response{StatusCode: code, Header: header, Body: io.NopCloser(strings.NewReader(string(content))), Request: r}, nil
}

func (w *fakeWeb) download(ctx context.Context, save func(string) error, addresses ...string) (map[string]string, error) {
	var pictures []*picture
	for _, address := range addresses {
		pictures = append(pictures, &picture{addresses: strings.Fields(address)})
	}
	d := downloader{
		client: &http.Client{Transport: w},
		save:   func(address, _ string, _ []byte) error { return save(address) },
		local:  func(int64) ([]byte, error) { return nil, errNoFile },
		site:   func(string) ([]byte, error) { return nil, errNoFile },
	}
	lost, err := d.run(ctx, pictures)
	reasons := map[string]string{}
	for p, err := range lost {
		reasons[p.tag()] = err.Error()
	}
	return reasons, err
}

func saveNothing(string) error { return nil }

func ok(*http.Request) (int, string, error) { return 200, "", nil }

func TestDownloadIsPolite(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		web := &fakeWeb{answer: func(r *http.Request) (int, string, error) {
			time.Sleep(time.Second)
			if r.URL.Hostname() == "from.example" {
				return 302, "http://h1.example" + r.URL.Path + "-moved", nil
			}
			return 200, "", nil
		}}
		var addresses []string
		for host := range 20 {
			for i := range 5 {
				addresses = append(addresses, fmt.Sprintf("http://h%d.example/%d.gif", host, i))
			}
		}
		for i := range 5 {
			addresses = append(addresses, fmt.Sprintf("http://from.example/%d.gif", i))
		}
		lost, err := web.download(t.Context(), saveNothing, addresses...)
		if err != nil || len(lost) > 0 {
			t.Errorf("error %v, lost %v", err, lost)
		}
		if web.most != parallelDomains || web.hasTwoAtSameTime {
			t.Errorf("%d requests at the same time, two for one domain: %t", web.most, web.hasTwoAtSameTime)
		}
		if count := len(web.starts["h1.example"]); count != 10 {
			t.Errorf("%d requests to the target of the redirects, want 10", count)
		}
		for host, starts := range web.starts {
			for i := 1; i < len(starts); i++ {
				if pause := starts[i].Sub(starts[i-1]) - time.Second; pause < requestInterval {
					t.Errorf("%s: pause %s", host, pause)
				}
			}
		}
	})
}

func TestDownloadSkipsDomain(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		web := &fakeWeb{answer: func(r *http.Request) (int, string, error) {
			switch host := r.URL.Hostname(); {
			case host == "slow.example":
				<-r.Context().Done()
				return 0, "", r.Context().Err()
			case host == "down.example", host == "weak.example" && r.URL.Path != "/2.gif":
				return 0, "", errors.New("connection refused")
			case host == "loop.example":
				return 302, r.URL.String(), nil
			}
			return 404, "", nil
		}}
		var addresses []string
		for _, host := range []string{"slow", "down", "weak", "gone"} {
			for i := range 5 {
				addresses = append(addresses, fmt.Sprintf("http://%s.example/%d.gif", host, i))
			}
		}
		addresses = append(addresses, "http://loop.example/", "http://", "http://b ad.example/", "http://forum.veloufa.ru/download/file.php?id=1")
		start := time.Now()
		lost, err := web.download(t.Context(), saveNothing, addresses...)
		if err != nil || len(lost) != len(addresses) {
			t.Errorf("error %v, lost %d of %d", err, len(lost), len(addresses))
		}
		for host, want := range map[string]int{"slow.example": 3, "down.example": 3, "weak.example": 5, "gone.example": 5, "loop.example": maxRedirects, "forum.veloufa.ru": 0} {
			if got := len(web.starts[host]); got != want {
				t.Errorf("%s: %d requests, want %d", host, got, want)
			}
		}
		for address, want := range map[string]string{
			"http://slow.example/0.gif":                      "нет ответа за 20 секунд",
			"http://slow.example/4.gif":                      "домен не отвечает",
			"http://down.example/0.gif":                      "connection refused",
			"http://gone.example/4.gif":                      "ответ 404",
			"http://loop.example/":                           "слишком много перенаправлений",
			"http://":                                        "неверный адрес",
			"http://forum.veloufa.ru/download/file.php?id=1": "нет файла",
		} {
			if lost[address] != want {
				t.Errorf("%s: %q, want %q", address, lost[address], want)
			}
		}
		if spent := time.Since(start); spent != 3*pictureTimeout+2*requestInterval {
			t.Errorf("the download took %s", spent)
		}
	})
}

func TestDownloadStops(t *testing.T) {
	t.Parallel()
	addresses := []string{"http://a.example/1.gif", "http://a.example/2.gif", "http://a.example/3.gif", "http://a.example/4.gif", "http://a.example/5.gif"}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		saved := 0
		_, err := (&fakeWeb{answer: ok}).download(ctx, func(string) error {
			if saved++; saved == 3 {
				cancel()
			}
			return nil
		}, addresses...)
		if !errors.Is(err, context.Canceled) || saved != 3 {
			t.Errorf("error %v, saved %d", err, saved)
		}
		full := errors.New("disk is full")
		web := &fakeWeb{answer: ok}
		if _, err = web.download(t.Context(), func(string) error { return full }, addresses...); !errors.Is(err, full) || len(web.starts["a.example"]) != 1 {
			t.Errorf("error %v, want %v", err, full)
		}
	})
}

func TestDownloadAsksOneTime(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		web := &fakeWeb{answer: func(r *http.Request) (int, string, error) {
			return map[bool]int{true: 200, false: 404}[r.URL.Hostname() == "tag.example"], "", nil
		}}
		lost, err := web.download(t.Context(), saveNothing,
			"http://a.example/big.gif http://tag.example/1.gif", "http://b.example/big.gif http://tag.example/1.gif", "http://a.example/big.gif http://tag.example/2.gif")
		if err != nil || len(lost) > 0 || len(web.starts["tag.example"]) != 2 || len(web.starts["a.example"]) != 1 {
			t.Errorf("error %v, lost %v, requests %v", err, lost, web.starts)
		}
	})
}

func TestNoLocalAddresses(t *testing.T) {
	t.Parallel()
	for address, isLocal := range map[string]bool{
		"127.0.0.1:80": true, "10.1.2.3:80": true, "172.16.0.1:80": true, "192.168.1.1:80": true, "169.254.169.254:80": true, "0.0.0.0:80": true,
		"[::1]:80": true, "[fe80::1]:80": true, "[fd00::1]:80": true, "[::ffff:127.0.0.1]:80": true, "[::ffff:10.0.0.1]:80": true,
		"93.184.216.34:80": false, "[2606:4700::1111]:443": false,
	} {
		if err := refuseLocal("tcp", address, nil); (err != nil) != isLocal {
			t.Errorf("%s: error %v", address, err)
		}
	}

	var requests []string
	var secret string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Host+r.URL.Path+" "+r.UserAgent())
		http.Redirect(w, r, secret, http.StatusFound)
	}))
	defer server.Close()
	secret = server.URL + "/secret.gif"
	client := NewClient()
	guarded := client.Transport.(*http.Transport)
	dial := guarded.DialContext
	guarded.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address == "public.example:80" {
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		}
		return dial(ctx, network, address)
	}
	d := downloader{client: client}
	p := &picture{addresses: []string{"http://public.example/a.gif"}}
	lost, err := d.run(t.Context(), []*picture{p})
	if err != nil || lost[p] == nil || !strings.Contains(lost[p].Error(), "не публичный") {
		t.Errorf("error %v, lost %v", err, lost)
	}
	if want := "public.example/a.gif " + userAgent; strings.Join(requests, "\n") != want {
		t.Errorf("requests %q, want %q", requests, want)
	}
}
