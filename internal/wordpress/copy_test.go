package wordpress_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/mysql"
	"github.com/alff0x1f/tk-sputnik.org/internal/wordpress"
)

// gifImage has one pixel.
const gifImage = "47494638396101000100800000000000ffffff21f90401000000002c00000000010001000002024401003b"

func onePixel(t *testing.T) []byte {
	t.Helper()
	content, err := hex.DecodeString(gifImage)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func queryText(t *testing.T, pool *pgxpool.Pool, query string, args ...any) string {
	t.Helper()
	var value string
	if err := pool.QueryRow(t.Context(), "SELECT coalesce(("+query+")::text, '')", args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func expect(t *testing.T, name, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n%s\nwant:\n%s", name, got, want)
	}
}

// fakeMySQL answers with the rows of the table in the query.
func fakeMySQL(rows map[string]string, queries *[]string) mysql.Source {
	return func(_ context.Context, query string, w io.Writer) error {
		*queries = append(*queries, query)
		_, table, _ := strings.Cut(query, " FROM wp_")
		table, _, _ = strings.Cut(table, " ")
		if rows[table] == "error" {
			return errors.New("mysql is down")
		}
		_, err := io.WriteString(w, rows[table])
		return err
	}
}

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) { return t(r) }

func answer(status int, body []byte) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(body))}
}

func TestCopyAndFiles(t *testing.T) {
	t.Parallel()
	pool := apptest.OpenEmptyDB(t)
	schema := queryText(t, pool, "SELECT current_schema() || '_copy'")
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })
	const date = "2010-05-01 10:00:00"
	post := func(id, kind, parent, text string) string {
		return strings.Join([]string{id, "1", date, date, kind, "name", "Заголовок", text, "", parent, "0", "", ""}, "\t") + "\n"
	}
	rows := map[string]string{
		"posts": post("1", "post", "0", `Привет,\nмир\t\\ "x"`+"\r"+` <a href="http://lh3.ggpht.com/a/b/c/d/photo.jpg?imgmax=800"><img src="http://lh3.ggpht.com/a/b/c/d/s144-c/photo.jpg"></a>`+
			`<img src="http://www.veloufa.ru/wp-content/uploads/2010/big-300x200.gif"><img src="http://www.veloufa.ru/wp-includes/images/smilies/icon_smile.gif">`+
			`<a href="http://static.veloufa.ru/files/track.kml">трек</a><img src="http://static.veloufa.ru/lost.jpg">[gallery exclude="4"]`) +
			post("2", "attachment", "1", "") + post("3", "attachment", "0", "") + post("4", "attachment", "1", "") +
			post("5", "post", "0", `<img src="http://example.org/page.jpg">`),
		"postmeta": "1\t2\t_wp_attached_file\tgallery.gif\n2\t3\t_wp_attached_file\tcover.gif\n3\t4\t_wp_attached_file\tskipped.gif\n4\t1\t_thumbnail_id\t3\n",
		"users":    "1\tanna\tanna@example.com\t" + date + "\tАнна\n",
	}
	var queries []string
	if err := wordpress.Copy(t.Context(), pool, schema, fakeMySQL(rows, &queries), io.Discard); err != nil {
		t.Fatal(err)
	}
	expect(t, "text", queryText(t, pool, "SELECT split_part(post_content, ' <a', 1) FROM "+schema+".posts WHERE id = 1"), "Привет,\nмир\t\\ \"x\"\r")
	expect(t, "email", queryText(t, pool, "SELECT user_email FROM "+schema+".users"), "anna@example.com")
	expect(t, "secrets", queryText(t, pool, `SELECT string_agg(DISTINCT column_name, ' ') FROM information_schema.columns
		WHERE table_schema = $1 AND column_name ~* 'pass|_ip|key|agent' AND column_name <> 'meta_key'`, schema), "")
	all := strings.ToLower(strings.Join(queries, "\n"))
	for _, secret := range []string{"user_pass", "activation", "author_ip", "session", "post_password"} {
		if strings.Contains(all, secret) {
			t.Errorf("the queries read %s", secret)
		}
	}
	for _, want := range []string{"post_status = 'publish'", "comment_approved = '1'"} {
		if !strings.Contains(all, want) {
			t.Errorf("no query has the condition %s", want)
		}
	}

	dir := t.TempDir()
	uploads := fstest.MapFS{"2010/big.gif": {Data: onePixel(t)}, "2010/big-300x200.gif": {Data: []byte("small")}, "files/track.kml": {Data: []byte("<kml/>")},
		"gallery.gif": {Data: append(onePixel(t), 1)}, "cover.gif": {Data: append(onePixel(t), 2)}, "skipped.gif": {Data: onePixel(t)}}
	requests := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.Host == "example.org" {
			return answer(http.StatusOK, []byte("<html>")), nil
		}
		expect(t, "request", r.URL.String(), "https://lh3.ggpht.com/a/b/c/d/s1600/photo.jpg")
		return answer(http.StatusOK, append(onePixel(t), 3)), nil
	})}
	save := func() string {
		t.Helper()
		var report strings.Builder
		if err := wordpress.Files(t.Context(), pool, schema, uploads, dir, client, &report); err != nil {
			t.Fatal(err)
		}
		return report.String()
	}
	const failures = `  http://example.org/page.jpg: ответ не картинка, записи [5]
  http://veloufa.ru/wp-content/uploads/lost.jpg: нет в папке uploads, записи [1]
`
	expect(t, "report", save(), "\nАдресов: 7, сохранено сейчас: 5, без файла: 2\n"+failures)
	list := "SELECT string_agg(replace(address, 'http://veloufa.ru/wp-content/uploads/', '') || ' ' || right(name, 5), E'\\n' ORDER BY address COLLATE \"C\") FROM " + schema + ".files"
	saved := queryText(t, pool, list)
	if !strings.Contains(saved, "2010/big-300x200.gif ") || !strings.Contains(saved, "files/track.kml ") || strings.Contains(saved, "skipped") {
		t.Errorf("files:\n%s", saved)
	}
	original := queryText(t, pool, "SELECT name FROM "+schema+".files WHERE address LIKE '%big-300x200.gif'")
	if content, err := os.ReadFile(dir + "/" + original); err != nil || !bytes.Equal(content, onePixel(t)) { //nolint:gosec // a file of this test
		t.Errorf("the original is not saved: %v", err)
	}

	requests = 0
	if err := wordpress.Copy(t.Context(), pool, schema, fakeMySQL(rows, &queries), io.Discard); err != nil {
		t.Fatal(err)
	}
	expect(t, "second report", save(), "\nАдресов: 7, сохранено сейчас: 0, без файла: 2\n"+failures)
	expect(t, "files after a second copy", queryText(t, pool, list), saved)
	if requests != 1 {
		t.Errorf("the second run made %d requests, want 1 for the missing file", requests)
	}
	if err := os.Remove(dir + "/" + original); err != nil {
		t.Fatal(err)
	}
	if report := save(); !strings.Contains(report, "сохранено сейчас: 1,") {
		t.Errorf("a lost file does not come back: %s", report)
	}

	rows["comments"] = "error"
	rows["posts"] = ""
	if err := wordpress.Copy(t.Context(), pool, schema, fakeMySQL(rows, &queries), io.Discard); err == nil || !strings.Contains(err.Error(), "mysql is down") {
		t.Errorf("error %v", err)
	}
	expect(t, "posts after a failure", queryText(t, pool, "SELECT count(*) FROM "+schema+".posts"), "5")
}
