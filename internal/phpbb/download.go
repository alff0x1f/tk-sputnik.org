package phpbb

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/fetch"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	parallelDomains = 8
	requestInterval = 500 * time.Millisecond
	pictureTimeout  = 20 * time.Second
	maxFailures     = 3
	maxRedirects    = 10
	// maxPixels protects the memory from a small file with a very large image.
	maxPixels = 100_000_000
	userAgent = "Mozilla/5.0 (compatible; picture-archive/1.0)"
)

var (
	errSkipped    = errors.New("домен не отвечает")
	errNotPicture = errors.New("ответ не картинка")
	errDamaged    = errors.New("картинка повреждена")
	errPixels     = errors.New("в картинке слишком много точек")
	errFalse      = errors.New("картинка-заглушка")
	errRedirects  = errors.New("слишком много перенаправлений")
	errAddress    = errors.New("неверный адрес")
)

// NewClient returns a client that connects only to public addresses. It ignores the proxy of the environment, because
// a proxy hides the real address.
func NewClient() *http.Client {
	dialer := &net.Dialer{Timeout: pictureTimeout, Control: refuseLocal}
	return &http.Client{Transport: &http.Transport{
		DialContext:         dialer.DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConnsPerHost: 1,
		IdleConnTimeout:     5 * time.Second,
	}}
}

// refuseLocal sees the real IP address of each connection, after DNS and after a redirect.
func refuseLocal(_, address string, _ syscall.RawConn) error {
	target, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if ip := target.Addr().Unmap(); !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return fmt.Errorf("адрес %s не публичный", ip)
	}
	return nil
}

// picture is an image of one or more posts.
type picture struct {
	addresses []string
	posts     []int64
}

// tag is the address that the author wrote in the post.
func (p *picture) tag() string { return p.addresses[len(p.addresses)-1] }

// fatalError is a problem of this computer, not of one picture.
type fatalError struct{ error }

// downloader asks each address at most one time.
type downloader struct {
	client *http.Client
	// known is true for the addresses that already have a good file.
	known map[string]bool
	// local reads an attachment of the old forum.
	local func(id int64) ([]byte, error)
	// site reads a file of the old site. After an error, the address goes to the network.
	site func(name string) ([]byte, error)
	save func(address, name string, content []byte) error
	// progress gets the count of the pictures that are ready. It is optional.
	progress func(count int)

	mu       sync.Mutex
	domains  map[string]*domain
	attempts map[string]*attempt
	ready    int
}

// domain has one request at a time.
type domain struct {
	// turn is a channel and not a mutex, because synctest can wait for it.
	turn     chan struct{}
	last     time.Time
	failures int
}

type attempt struct {
	done chan struct{}
	err  error
}

// run returns the reason for each picture without a file. After an error, all files that it saved are complete.
func (d *downloader) run(ctx context.Context, pictures []*picture) (map[*picture]error, error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	d.domains, d.attempts = map[string]*domain{}, map[string]*attempt{}

	groups := map[string][]*picture{}
	for _, p := range pictures {
		name := domainOf(p.addresses[0])
		groups[name] = append(groups[name], p)
	}
	var order [][]*picture
	for _, group := range groups {
		order = append(order, group)
	}
	// The largest domain needs the most time, so it starts first.
	slices.SortFunc(order, func(a, b []*picture) int {
		return cmp.Or(len(b)-len(a), strings.Compare(a[0].addresses[0], b[0].addresses[0]))
	})

	lost := map[*picture]error{}
	queue := make(chan []*picture)
	var workers sync.WaitGroup
	for range parallelDomains {
		workers.Go(func() {
			for group := range queue {
				for _, p := range group {
					err := d.find(ctx, p)
					if fatal, ok := errors.AsType[fatalError](err); ok {
						stop(fatal.error)
					}
					if ctx.Err() != nil {
						break
					}
					d.finish(p, err, lost)
				}
			}
		})
	}
	for _, group := range order {
		select {
		case queue <- group:
		case <-ctx.Done():
		}
	}
	close(queue)
	workers.Wait()
	return lost, context.Cause(ctx)
}

func (d *downloader) finish(p *picture, err error, lost map[*picture]error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err != nil {
		lost[p] = err
	}
	if d.ready++; d.progress != nil {
		d.progress(d.ready)
	}
}

// find stops at the first address with a good file. The error is about the last address.
func (d *downloader) find(ctx context.Context, p *picture) error {
	var err error
	for _, address := range p.addresses {
		if d.known[address] {
			return nil
		}
		err = d.try(ctx, address)
		if _, isFatal := errors.AsType[fatalError](err); err == nil || isFatal || ctx.Err() != nil {
			return err
		}
	}
	return err
}

func (d *downloader) try(ctx context.Context, address string) error {
	d.mu.Lock()
	a, isOld := d.attempts[address]
	if !isOld {
		a = &attempt{done: make(chan struct{})}
		d.attempts[address] = a
	}
	d.mu.Unlock()
	if isOld {
		<-a.done
		return a.err
	}
	defer close(a.done)
	a.err = d.download(ctx, address)
	return a.err
}

func (d *downloader) download(ctx context.Context, address string) error {
	content, err := d.fetch(ctx, address)
	if err != nil {
		return err
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return errNotPicture
	}
	if config.Width*config.Height > maxPixels {
		return errPixels
	}
	if err := media.Verify(content); err != nil {
		return errDamaged
	}
	name, err := media.ImageName(content)
	if err != nil {
		return errNotPicture
	}
	if isFalseImage(name) {
		return errFalse
	}
	if err := d.save(address, name, content); err != nil {
		return fatalError{err}
	}
	return nil
}

// redirectError stops the client after one request, because the next one can be for a different domain.
type redirectError struct{ target *url.URL }

func (redirectError) Error() string { return "перенаправление" }

// fetch follows the redirects. The time in the queue of a domain is not a part of the timeout.
func (d *downloader) fetch(ctx context.Context, address string) ([]byte, error) {
	client := *d.client
	client.CheckRedirect = func(next *http.Request, _ []*http.Request) error { return redirectError{next.URL} }
	client.Transport = agent{client.Transport}
	left := pictureTimeout
	for range maxRedirects {
		if id, ok := forumFile(address); ok {
			return d.local(id)
		}
		if name, ok := siteFile(address); ok {
			if content, err := d.site(name); err == nil && len(content) > 0 {
				return content, nil
			}
		}
		u, err := url.Parse(address)
		if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" {
			return nil, errAddress
		}
		host, err := d.enter(ctx, strings.ToLower(u.Hostname()))
		if err != nil {
			return nil, err
		}
		start := time.Now()
		content, err := fetch.Get(ctx, &client, address, left)
		left -= time.Since(start)
		redirect, isRedirect := errors.AsType[redirectError](err)
		_, isStatus := errors.AsType[fetch.StatusError](err)
		host.leave(err == nil || isRedirect || isStatus || errors.Is(err, fetch.ErrTooLarge))
		if !isRedirect {
			return content, reason(err)
		}
		address = redirect.target.String()
	}
	return nil, errRedirects
}

// reason removes the address from a network error, because the report has it already.
func reason(err error) error {
	if outer, ok := errors.AsType[*url.Error](err); ok {
		err = outer.Err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("нет ответа за 20 секунд")
	}
	return err
}

// enter waits for the turn of a request to the domain.
func (d *downloader) enter(ctx context.Context, name string) (*domain, error) {
	d.mu.Lock()
	host := d.domains[name]
	if host == nil {
		host = &domain{turn: make(chan struct{}, 1)}
		d.domains[name] = host
	}
	d.mu.Unlock()
	select {
	case host.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if host.failures >= maxFailures {
		<-host.turn
		return nil, errSkipped
	}
	select {
	case <-time.After(time.Until(host.last.Add(requestInterval))):
		return host, nil
	case <-ctx.Done():
		<-host.turn
		return nil, ctx.Err()
	}
}

func (h *domain) leave(answered bool) {
	h.last = time.Now()
	h.failures++
	if answered {
		h.failures = 0
	}
	<-h.turn
}

type agent struct{ next http.RoundTripper }

func (a agent) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("User-Agent", userAgent)
	return cmp.Or(a.next, http.DefaultTransport).RoundTrip(r)
}
