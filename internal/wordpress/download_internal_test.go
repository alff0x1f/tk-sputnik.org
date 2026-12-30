package wordpress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type fakeSite struct {
	mu       sync.Mutex
	requests []time.Time
	answer   func(address string, request int) (int, error)
}

func (s *fakeSite) RoundTrip(r *http.Request) (*http.Response, error) {
	s.mu.Lock()
	s.requests = append(s.requests, time.Now())
	number := len(s.requests)
	s.mu.Unlock()
	status, err := s.answer(r.URL.String(), number)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("content"))}, nil
}

func photos(count int) []string {
	var addresses []string
	for i := range count {
		addresses = append(addresses, fmt.Sprintf("https://lh3.ggpht.com/a/b/c/%d/s1600/x.jpg", i))
	}
	return addresses
}

func TestDownload(t *testing.T) {
	t.Parallel()
	alwaysOpen := "https://lh3.ggpht.com/a/b/c/open/s1600/x.jpg"
	tests := []struct {
		name          string
		count         int
		working       string
		answer        func(address string, request int) (int, error)
		saved, failed int
		requests      int
		least         time.Duration
		err           error
	}{
		{"slow", 21, "", func(string, int) (int, error) { return 200, nil }, 21, 0, 21, 10 * time.Second, nil},
		{"a network error passes", 1, "", func(_ string, request int) (int, error) {
			if request < 3 {
				return 0, errors.New("no network")
			}
			return 200, nil
		}, 1, 0, 3, 12 * time.Second, nil},
		{"a server error stays", 1, "", func(string, int) (int, error) { return 500, nil }, 0, 1, 5, 60 * time.Second, nil},
		{"not found", 30, "", func(string, int) (int, error) { return 404, nil }, 0, 30, 30, 0, nil},
		{"Google refuses", 40, "", func(_ string, request int) (int, error) {
			if request <= 5 {
				return 200, nil
			}
			return 403, nil
		}, 5, 10, -1, 0, errRefused},
		{"Google refuses from the start", 40, "", func(string, int) (int, error) { return 429, nil }, 0, 10, -1, 0, errRefused},
		{"many closed photos", 40, alwaysOpen, func(address string, _ int) (int, error) {
			if address == alwaysOpen {
				return 200, nil
			}
			return 403, nil
		}, 0, 40, 44, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				site := &fakeSite{answer: tt.answer}
				saved := 0
				start := time.Now()
				d := downloader{client: &http.Client{Transport: site}, working: tt.working}
				failed, err := d.run(t.Context(), photos(tt.count), func(string, []byte) error { saved++; return nil })
				if !errors.Is(err, tt.err) {
					t.Errorf("error %v, want %v", err, tt.err)
				}
				// The second worker can finish one more photo before the stop.
				extra := len(failed) - tt.failed
				if saved != tt.saved || extra != 0 && (tt.err == nil || extra != 1) {
					t.Errorf("saved %d, failed %d, want %d and %d", saved, len(failed), tt.saved, tt.failed)
				}
				if tt.requests >= 0 && len(site.requests) != tt.requests {
					t.Errorf("%d requests, want %d", len(site.requests), tt.requests)
				}
				if spent := time.Since(start); spent < tt.least {
					t.Errorf("the download took %s, want at least %s", spent, tt.least)
				}
				for i := 2; i < len(site.requests); i++ {
					if site.requests[i].Sub(site.requests[i-2]) < time.Second {
						t.Fatalf("three requests in one second: %v", site.requests[i-2:i+1])
					}
				}
			})
		})
	}
}

func TestDownloadStops(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		site := &fakeSite{answer: func(string, int) (int, error) { return 200, nil }}
		saved := 0
		d := downloader{client: &http.Client{Transport: site}}
		_, err := d.run(ctx, photos(10), func(string, []byte) error {
			if saved++; saved == 3 {
				cancel()
			}
			return nil
		})
		if !errors.Is(err, context.Canceled) || saved != 3 {
			t.Errorf("error %v, saved %d", err, saved)
		}
		full := errors.New("disk is full")
		_, err = d.run(t.Context(), photos(10), func(string, []byte) error { return fatalError{full} })
		if !errors.Is(err, full) {
			t.Errorf("error %v, want %v", err, full)
		}
	})
}

func TestAddresses(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]string{
		"http://lh4.ggpht.com/-a/b/c/d/s144-c/my%252520photo.jpg":                   "https://lh4.ggpht.com/-a/b/c/d/s1600/my%252520photo.jpg",
		"http://lh4.ggpht.com/-a/b/c/d/photo.jpg?imgmax=800":                        "https://lh4.ggpht.com/-a/b/c/d/s1600/photo.jpg",
		"https://lh4.googleusercontent.com/-a/b/c/d/w600-h345-no/x.png":             "https://lh4.googleusercontent.com/-a/b/c/d/s1600/x.png",
		"https://lh3.googleusercontent.com/abcdefghijklmnopqrstuvwxyz=w788-h592-no": "https://lh3.googleusercontent.com/abcdefghijklmnopqrstuvwxyz=s1600",
		"http://static.veloufa.ru/files/%D0%BA%D0%B0%D1%80%D1%82%D0%B0.kml":         uploads + "files/карта.kml",
		"https://WWW.veloufa.ru/wp-content/uploads/2012/a-300x200.jpg":              uploads + "2012/a-300x200.jpg",
		"//old.veloufa.ru/wp-content/uploads/a.jpg":                                 uploads + "a.jpg",
		"http://www.veloufa.ru/wp-includes/images/smilies/icon_smile.gif":           "",
		"http://forum.veloufa.ru/images/smilies/smile.gif":                          "",
		"http://www.veloufa.ru/some-post/":                                          "",
		"http://":                                                                   "",
		"data:image/png;base64,xx":                                                  "",
		"http://ic.pics.livejournal.com/a/1/71137_600.jpg":                          "http://ic.pics.livejournal.com/a/1/71137_600.jpg",
	} {
		if got := fileAddress(address); got != want {
			t.Errorf("%s: %q, want %q", address, got, want)
		}
	}
	for _, tt := range []struct {
		image, link, want string
		same              bool
	}{
		{uploads + "a-300x200.jpg", uploads + "a.jpg", uploads + "a.jpg", true},
		{uploads + "image_thumb12.png", uploads + "image12.png", uploads + "image12.png", true},
		{uploads + "map_thumb.jpg", uploads + "map.png", uploads + "map.png", true},
		{uploads + "one-300x200.jpg", uploads + "two.jpg", uploads + "one-300x200.jpg", false},
		{uploads + "a.jpg", "http://example.org/", uploads + "a.jpg", false},
		{uploads + "a.jpg", "", uploads + "a.jpg", false},
		{"http://lh3.ggpht.com/a/b/c/d/s72-c/x.jpg", "http://lh3.ggpht.com/a/b/c/d/s800/x.jpg", "https://lh3.ggpht.com/a/b/c/d/s1600/x.jpg", true},
	} {
		if got, same := photoAddress(tt.image, tt.link); got != tt.want || same != tt.same {
			t.Errorf("%s with the link %s: %s %t", tt.image, tt.link, got, same)
		}
	}
}

func TestDownloadOtherHosts(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		answer   func(string, int) (int, error)
		requests int
		saved    int
	}{
		"the host does not exist": {func(string, int) (int, error) { return 0, errors.New("no such host") }, deadTries, 0},
		"the server opens the photo slowly": {func(_ string, request int) (int, error) {
			return map[bool]int{true: 200, false: 502}[request >= 4], nil
		}, 4, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				site := &fakeSite{answer: tt.answer}
				saved := 0
				d := downloader{client: &http.Client{Transport: site}}
				failed, err := d.run(t.Context(), []string{"http://a.example/x.jpg"}, func(string, []byte) error { saved++; return nil })
				if err != nil || saved != tt.saved || len(failed) != 1-tt.saved || len(site.requests) != tt.requests {
					t.Errorf("error %v, saved %d, failed %d, %d requests, want %d", err, saved, len(failed), len(site.requests), tt.requests)
				}
			})
		})
	}
}
