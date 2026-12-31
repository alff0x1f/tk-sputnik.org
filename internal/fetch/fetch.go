// Package fetch makes one request for a file of another server. The commands that copy the old sites use it.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxFileSize = 64 << 20

// ErrTooLarge is for a file of more than 64 MB.
var ErrTooLarge = errors.New("файл слишком большой")

// StatusError is an answer with a code that is not 200.
type StatusError int

func (e StatusError) Error() string { return fmt.Sprintf("ответ %d", int(e)) }

// Get returns the content of a file. The timeout includes the time to read it.
func Get(ctx context.Context, client *http.Client, address string, timeout time.Duration) (content []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, StatusError(response.StatusCode)
	}
	content, err = io.ReadAll(io.LimitReader(response.Body, maxFileSize+1))
	if err == nil && len(content) > maxFileSize {
		return nil, ErrTooLarge
	}
	return content, err
}
