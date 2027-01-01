package channels

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

// pipeListener gives one connection.
type pipeListener struct {
	connections chan net.Conn
}

func (l pipeListener) Accept() (net.Conn, error) {
	connection, ok := <-l.connections
	if !ok {
		return nil, net.ErrClosed
	}
	return connection, nil
}

func (l pipeListener) Close() error   { close(l.connections); return nil }
func (l pipeListener) Addr() net.Addr { return &net.UnixAddr{} }

func TestTimeForPhotos(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, address string
		// pause is the time in the middle of the form, and work is the time of the server after the form.
		pause, work time.Duration
		want        string
	}{
		{"text", "/", 9 * time.Second, 0, "whole form"},
		{"slow text", "/", 11 * time.Second, 0, "error"},
		{"photos", "/?photos", 4 * time.Minute, 2 * time.Minute, "whole form"},
		{"slow photos", "/?photos", 6 * time.Minute, 0, "error"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				listener := pipeListener{make(chan net.Conn, 1)}
				server := &http.Server{ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second,
					Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if err := readForm(w, r); err != nil || r.PostForm.Get("text") != "Текст" {
							_, _ = io.WriteString(w, "error")
							return
						}
						time.Sleep(tt.work)
						if r.Context().Err() != nil {
							_, _ = io.WriteString(w, "stopped")
							return
						}
						_, _ = io.WriteString(w, "whole form")
					})}
				go func() { _ = server.Serve(listener) }()
				client, connection := net.Pipe()
				listener.connections <- connection
				defer func() {
					_ = client.Close()
					_ = server.Close()
					// The goroutines of this test must end before it.
					time.Sleep(time.Hour)
				}()

				var body bytes.Buffer
				form := multipart.NewWriter(&body)
				_ = form.WriteField("text", "Текст")
				_ = form.Close()
				half := body.Len() / 2
				go func() {
					_, _ = fmt.Fprintf(client, "POST %s HTTP/1.1\r\nHost: club\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s",
						tt.address, form.FormDataContentType(), body.Len(), body.Bytes()[:half])
					time.Sleep(tt.pause)
					_, _ = client.Write(body.Bytes()[half:])
				}()
				resp, err := http.ReadResponse(bufio.NewReader(client), nil)
				if err != nil {
					t.Fatal(err)
				}
				answer, _ := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if string(answer) != tt.want {
					t.Errorf("answer %q, want %q", answer, tt.want)
				}
			})
		})
	}
}
