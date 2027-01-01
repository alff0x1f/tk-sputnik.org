package phpbb_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/mysql"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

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

// fakeMySQL answers with one row for each table. The columns are the key, a text and a secret.
func fakeMySQL(text string, queries *[]string) mysql.Source {
	keys := map[string]string{"forums": "forum_id", "topics": "topic_id", "posts": "post_id", "users": "user_id",
		"attachments": "attach_id", "smilies": "smiley_id", "poll_options": "topic_id"}
	return func(_ context.Context, query string, w io.Writer) error {
		*queries = append(*queries, query)
		if _, table, ok := strings.Cut(query, "table_name = 'vu2_"); ok {
			table, _, _ = strings.Cut(table, "'")
			columns := keys[table] + "\tmediumint\npost_text\tmediumtext\nuser_password\tvarchar\nposter_ip\tvarchar\nuser_timezone\tdecimal\n"
			if table == "users" {
				columns += "user_avatar_type\ttinyint\nuser_avatar\tvarchar\n"
			}
			if table == "poll_options" {
				columns += "poll_option_id\ttinyint\n"
			}
			_, err := io.WriteString(w, columns)
			return err
		}
		row := "7\t" + text + "\t5.50"
		if strings.Contains(query, "user_avatar") {
			row += "\t1\t7_123.gif"
		}
		if strings.Contains(query, "poll_option_id") {
			row += "\t1"
		}
		_, err := io.WriteString(w, row+"\n")
		return err
	}
}

func TestCopy(t *testing.T) {
	t.Parallel()
	pool := apptest.OpenEmptyDB(t)
	schema := queryText(t, pool, "SELECT current_schema() || '_copy'")
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS "+schema+" CASCADE") })

	files := fstest.MapFS{"7.jpg": {Data: []byte("old")}, "7.gif": {Data: []byte("image")}, "8.gif": {Data: []byte("nobody")}}
	var queries []string
	for _, text := range []string{"Старый", `Привет,\nмир\t\\ "x"` + "\r"} {
		if err := phpbb.Copy(t.Context(), pool, schema, fakeMySQL(text, &queries), files, io.Discard); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(t.Context(), "CREATE TABLE IF NOT EXISTS "+schema+`.images (address text PRIMARY KEY, name text);
			INSERT INTO `+schema+".images VALUES ('http://a.example/', 'a.png') ON CONFLICT DO NOTHING"); err != nil {
			t.Fatal(err)
		}
	}
	expect(t, "text", queryText(t, pool, "SELECT string_agg(post_text, '') FROM "+schema+".posts"), "Привет,\nмир\t\\ \"x\"\r")
	expect(t, "tables", queryText(t, pool, "SELECT string_agg(table_name, ' ' ORDER BY table_name) FROM information_schema.tables WHERE table_schema = $1", schema),
		"attachments avatars forums images poll_options posts smilies topics users")
	expect(t, "avatars", queryText(t, pool, "SELECT string_agg(user_id || ' ' || encode(image, 'escape'), ',') FROM "+schema+".avatars"), "7 image")
	expect(t, "secrets", queryText(t, pool, `SELECT string_agg(DISTINCT column_name, ' ') FROM information_schema.columns
		WHERE table_schema = $1 AND column_name ~ 'password|_ip'`, schema), "")
	all := strings.Join(queries, "\n")
	if strings.Contains(all, "user_password") || strings.Contains(all, "poster_ip") || !strings.Contains(all, "FROM vu2_attachments WHERE in_message = 0") {
		t.Errorf("the queries read private data:\n%s", all)
	}

	broken := func(ctx context.Context, query string, w io.Writer) error {
		if err := fakeMySQL("Новый", &queries)(ctx, query, w); err != nil {
			return err
		}
		if strings.Contains(query, "FROM vu2_smilies") {
			return errors.New("mysql is down")
		}
		return nil
	}
	if err := phpbb.Copy(t.Context(), pool, schema, broken, files, io.Discard); err == nil || !strings.Contains(err.Error(), "mysql is down") {
		t.Errorf("error %v", err)
	}
	expect(t, "copy after a failure", queryText(t, pool, "SELECT left(post_text, 6) FROM "+schema+".posts"), "Привет")
	expect(t, "pictures after a second copy and a failure", queryText(t, pool, "SELECT string_agg(name, ' ') FROM "+schema+".images"), "a.png")
}
