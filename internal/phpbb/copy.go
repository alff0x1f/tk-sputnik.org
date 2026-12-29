// Package phpbb copies the old forum from MySQL and imports the copy into the tables of the site.
package phpbb

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Schema is the PostgreSQL schema of the raw copy.
const Schema = "phpbb"

const sourcePrefix = "vu2_"

// Source runs a query in MySQL and writes the rows in the format of «mysql --batch».
type Source func(ctx context.Context, query string, w io.Writer) error

// copiedTables has the key and the condition of each table. All other tables stay in MySQL,
// among them the private messages and the votes of persons.
var copiedTables = []struct{ name, key, condition string }{
	{"forums", "forum_id", ""},
	{"topics", "topic_id", ""},
	{"posts", "post_id", ""},
	{"users", "user_id", ""},
	// The other attachments are from private messages.
	{"attachments", "attach_id", "in_message = 0"},
	{"smilies", "smiley_id", ""},
	{"poll_options", "topic_id, poll_option_id", ""},
}

// secretColumns have passwords, the keys that replace them, and IP addresses.
var secretColumns = []string{"forum_password", "poster_ip", "user_ip", "user_password", "user_newpasswd",
	"user_actkey", "user_form_salt", "user_last_confirm_key"}

type column struct{ name, kind string }

// Copy makes the schema with the raw copy and the avatar files, or replaces it. If it fails, the older copy stays.
func Copy(ctx context.Context, pool *pgxpool.Pool, schema string, source Source, avatars fs.FS, log io.Writer) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		name := pgx.Identifier{schema}.Sanitize()
		if _, err := tx.Exec(ctx, "DROP SCHEMA IF EXISTS "+name+" CASCADE; CREATE SCHEMA "+name); err != nil {
			return fmt.Errorf("create schema: %w", err)
		}
		for _, table := range copiedTables {
			columns, err := readColumns(ctx, source, table.name)
			if err != nil {
				return fmt.Errorf("read columns of %s: %w", table.name, err)
			}
			count, err := copyTable(ctx, tx, source, pgx.Identifier{schema, table.name}.Sanitize(), columns,
				table.name, table.key, table.condition)
			if err != nil {
				return fmt.Errorf("copy %s: %w", table.name, err)
			}
			if _, err := fmt.Fprintf(log, "%s: %d\n", table.name, count); err != nil {
				return err
			}
		}
		count, err := copyAvatars(ctx, tx, schema, avatars)
		if err != nil {
			return fmt.Errorf("copy avatars: %w", err)
		}
		_, err = fmt.Fprintf(log, "avatars: %d\n", count)
		return err
	})
}

func readColumns(ctx context.Context, source Source, table string) ([]column, error) {
	var rows bytes.Buffer
	err := source(ctx, "SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = database() AND table_name = '"+
		sourcePrefix+table+"' ORDER BY ordinal_position", &rows)
	if err != nil {
		return nil, err
	}
	var columns []column
	lines := bufio.NewScanner(&rows)
	for lines.Scan() {
		name, kind, ok := strings.Cut(lines.Text(), "\t")
		if !ok {
			return nil, fmt.Errorf("unknown answer %q", lines.Text())
		}
		if !slices.Contains(secretColumns, name) {
			columns = append(columns, column{name, columnType(kind)})
		}
	}
	if len(columns) == 0 {
		return nil, errors.New("the table does not exist")
	}
	return columns, lines.Err()
}

func columnType(kind string) string {
	switch {
	case strings.HasSuffix(kind, "int"):
		return "bigint"
	case kind == "decimal":
		return "numeric"
	}
	return "text"
}

func copyTable(ctx context.Context, tx pgx.Tx, source Source, target string, columns []column, table, key, condition string) (int64, error) {
	var definitions, names []string
	for _, c := range columns {
		definitions = append(definitions, pgx.Identifier{c.name}.Sanitize()+" "+c.kind)
		names = append(names, "`"+c.name+"`")
	}
	if _, err := tx.Exec(ctx, "CREATE TABLE "+target+" ("+strings.Join(definitions, ", ")+", PRIMARY KEY ("+key+"))"); err != nil {
		return 0, fmt.Errorf("create table: %w", err)
	}
	query := "SELECT " + strings.Join(names, ", ") + " FROM " + sourcePrefix + table
	if condition != "" {
		query += " WHERE " + condition
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	reader, writer := io.Pipe()
	defer func() { _ = reader.Close() }()
	go func() { writer.CloseWithError(source(ctx, query, returnEscaper{writer})) }()
	tag, err := tx.Conn().PgConn().CopyFrom(ctx, reader, "COPY "+target+" FROM STDIN (NULL 'NULL')")
	return tag.RowsAffected(), err
}

// returnEscaper escapes carriage returns. MySQL escapes all other special characters in the same way as COPY needs.
type returnEscaper struct{ w io.Writer }

func (e returnEscaper) Write(p []byte) (int, error) {
	if _, err := e.w.Write(bytes.ReplaceAll(p, []byte("\r"), []byte(`\r`))); err != nil {
		return 0, err
	}
	return len(p), nil
}
