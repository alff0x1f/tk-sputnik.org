package wordpress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	parallelRequests = 2
	requestInterval  = 500 * time.Millisecond
	requestTimeout   = 2 * time.Minute
	maxTries         = 5
	// deadTries is for the hosts of other people that do not answer. Many of them do not exist any more, and each try is slow.
	deadTries    = 2
	firstWait    = 4 * time.Second
	maxRefusals  = 10
	maxFileSize  = 64 << 20
	progressStep = 200
)

var (
	errRefused  = errors.New("Google отказал в 10 фотографиях подряд. Всё скачанное сохранено, запустите команду позже ещё раз") //nolint:revive,staticcheck // the user reads it
	errNotImage = errors.New("ответ не картинка")
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Files saves the images and the documents of the posts into the directory and connects their addresses with the files.
// It gets only what is missing. The uploads directory has the files of the old site. The report has no private data.
func Files(ctx context.Context, pool *pgxpool.Pool, schema string, uploadsDir fs.FS, dir string, client *http.Client, report io.Writer) error {
	posts, err := findAddresses(ctx, pool, schema)
	if err != nil {
		return fmt.Errorf("find the addresses: %w", err)
	}
	table := pgx.Identifier{schema, "files"}.Sanitize()
	known, err := readFiles(ctx, pool, schema)
	if err != nil {
		return fmt.Errorf("read the list of files: %w", err)
	}
	var remote []string
	failed := map[string]error{}
	saved, working := 0, ""
	save := func(address string, content []byte) error {
		name, err := fileName(address, content)
		if err != nil {
			return err
		}
		if err := media.Save(dir, name, content); err != nil {
			return fatalError{err}
		}
		if _, err := pool.Exec(ctx, "INSERT INTO "+table+" (address, name) VALUES ($1, $2) ON CONFLICT (address) DO UPDATE SET name = excluded.name",
			address, name); err != nil {
			return fatalError{err}
		}
		if saved++; saved%progressStep == 0 {
			_, _ = fmt.Fprintf(report, "Сохранено файлов: %d\n", saved)
		}
		return nil
	}
	for _, address := range slices.Sorted(maps.Keys(posts)) {
		if name := known[address]; name != "" {
			if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
				if isGoogle(address) {
					working = address
				}
				continue
			}
		}
		file, isLocal := strings.CutPrefix(address, uploads)
		if !isLocal {
			remote = append(remote, address)
			continue
		}
		content, err := readUpload(uploadsDir, file)
		if err == nil {
			err = save(address, content)
		}
		if fatal := (fatalError{}); errors.As(err, &fatal) {
			return fatal.error
		}
		if err != nil {
			failed[address] = err
		}
	}
	// Google comes first: its photos are the most important, and dead hosts are slow.
	slices.SortStableFunc(remote, func(a, b string) int {
		switch {
		case isGoogle(a) == isGoogle(b):
			return 0
		case isGoogle(a):
			return -1
		}
		return 1
	})
	d := downloader{client: client, working: working}
	remoteFailed, err := d.run(ctx, remote, save)
	if err != nil {
		return err
	}
	maps.Copy(failed, remoteFailed)
	_, err = fmt.Fprintf(report, "\nАдресов: %d, сохранено сейчас: %d, без файла: %d\n", len(posts), saved, len(failed))
	for _, address := range slices.Sorted(maps.Keys(failed)) {
		if err == nil {
			_, err = fmt.Fprintf(report, "  %s: %v, записи %v\n", address, failed[address], posts[address])
		}
	}
	return err
}

// fatalError is a problem of this computer, not of one file.
type fatalError struct{ error }

func fileName(address string, content []byte) (string, error) {
	if hasType(address, documentTypes) {
		return media.Name(content, strings.ToLower(path.Ext(address))[1:]), nil
	}
	name, err := media.ImageName(content)
	if err != nil {
		return "", errNotImage
	}
	return name, nil
}

// readUpload prefers the original to the smaller copy that WordPress made.
func readUpload(files fs.FS, name string) ([]byte, error) {
	if original := smallerCopy.ReplaceAllString(name, "$1"); original != name {
		if content, err := fs.ReadFile(files, original); err == nil {
			return content, nil
		}
	}
	content, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, errors.New("нет в папке uploads")
	}
	return content, nil
}

// findAddresses returns the IDs of the posts for each address.
func findAddresses(ctx context.Context, db querier, schema string) (map[string][]int64, error) {
	files, err := readAttachments(ctx, db, schema)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT p.id, p.post_content, coalesce(m.meta_value, '') FROM %[1]s.posts p
		LEFT JOIN %[1]s.postmeta m ON m.post_id = p.id AND m.meta_key = '_thumbnail_id'
		WHERE p.post_type = 'post' ORDER BY p.id`, pgx.Identifier{schema}.Sanitize()))
	if err != nil {
		return nil, err
	}
	posts := map[string][]int64{}
	var id int64
	var text, cover string
	_, err = pgx.ForEachRow(rows, []any{&id, &text, &cover}, func() error {
		addresses := addressesOf(id, text, files)
		for _, coverID := range parseIDs(cover) {
			if file, ok := files.byID[coverID]; ok {
				addresses = append(addresses, uploads+file.File)
			}
		}
		for _, address := range addresses {
			if !slices.Contains(posts[address], id) {
				posts[address] = append(posts[address], id)
			}
		}
		return nil
	})
	return posts, err
}

func readFiles(ctx context.Context, db querier, schema string) (map[string]string, error) {
	rows, err := db.Query(ctx, "SELECT address, name FROM "+pgx.Identifier{schema, "files"}.Sanitize())
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	var address, name string
	_, err = pgx.ForEachRow(rows, []any{&address, &name}, func() error {
		files[address] = name
		return nil
	})
	return files, err
}

// downloader is slow on purpose, so Google does not block the address of the user.
type downloader struct {
	client *http.Client
	// working is a Google photo that opened before.
	working string

	turns    <-chan time.Time
	mu       sync.Mutex
	refusals int
}

type statusError int

func (e statusError) Error() string { return fmt.Sprintf("ответ %d", int(e)) }

func (e statusError) isRefusal() bool {
	return e == http.StatusForbidden || e == http.StatusTooManyRequests
}

func (e statusError) isTemporary() bool { return e == http.StatusTooManyRequests || e >= 500 }

// run returns the addresses without a file. After an error, all files that it saved are complete.
func (d *downloader) run(ctx context.Context, addresses []string, save func(string, []byte) error) (map[string]error, error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	ticker := time.NewTicker(requestInterval)
	defer ticker.Stop()
	d.turns = ticker.C

	failed := map[string]error{}
	queue := make(chan string)
	var workers sync.WaitGroup
	for range parallelRequests {
		workers.Go(func() {
			for address := range queue {
				content, err := d.fetch(ctx, address)
				if ctx.Err() != nil {
					continue
				}
				d.mu.Lock()
				if err == nil {
					err = save(address, content)
				}
				if err != nil {
					failed[address] = err
				}
				d.mu.Unlock()
				if fatal := (fatalError{}); errors.As(err, &fatal) {
					stop(fatal.error)
				} else if d.isBlocked(ctx, address, err) {
					stop(errRefused)
				}
			}
		})
	}
	for _, address := range addresses {
		select {
		case queue <- address:
		case <-ctx.Done():
		}
	}
	close(queue)
	workers.Wait()
	return failed, context.Cause(ctx)
}

// isBlocked counts the refusals in sequence. Some posts have many photos that are closed forever, so before the stop
// it asks for a photo that opened before.
func (d *downloader) isBlocked(ctx context.Context, address string, err error) bool {
	if !isGoogle(address) {
		return false
	}
	d.mu.Lock()
	var status statusError
	switch {
	case err == nil:
		d.refusals, d.working = 0, address
	case errors.As(err, &status) && status.isRefusal():
		d.refusals++
	case errors.As(err, &status) || errors.Is(err, errNotImage):
		d.refusals = 0
	}
	isLimit, working := d.refusals >= maxRefusals, d.working
	if isLimit {
		d.refusals = 0
	}
	d.mu.Unlock()
	if !isLimit {
		return false
	}
	if working == "" {
		return true
	}
	_, err = d.fetch(ctx, working)
	return err != nil
}

func (d *downloader) fetch(ctx context.Context, address string) ([]byte, error) {
	wait := firstWait
	for try := 1; ; try++ {
		select {
		case <-d.turns:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		content, err := d.get(ctx, address)
		status, isStatus := errors.AsType[statusError](err)
		tries := maxTries
		if !isStatus && !isGoogle(address) {
			tries = deadTries
		}
		if err == nil || isStatus && !status.isTemporary() || try >= tries {
			return content, err
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		wait *= 2
	}
}

func (d *downloader) get(ctx context.Context, address string) (content []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := d.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, statusError(response.StatusCode)
	}
	content, err = io.ReadAll(io.LimitReader(response.Body, maxFileSize+1))
	if err == nil && len(content) > maxFileSize {
		return nil, errors.New("файл слишком большой")
	}
	return content, err
}
