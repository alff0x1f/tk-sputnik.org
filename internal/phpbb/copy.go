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

	"github.com/alff0x1f/tk-sputnik.org/internal/mysql"
)

// Schema is the PostgreSQL schema of the raw copy.
const Schema = "phpbb"

const sourcePrefix = "vu2_"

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

// Copy makes the schema with the raw copy and the avatar files, or replaces it. If it fails, the older copy stays.
// The table of the downloaded pictures always stays.
func Copy(ctx context.Context, pool *pgxpool.Pool, schema string, source mysql.Source, avatars fs.FS, log io.Writer) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := clearSchema(ctx, tx, schema); err != nil {
			return fmt.Errorf("create schema: %w", err)
		}
		for _, table := range copiedTables {
			columns, err := readColumns(ctx, source, table.name)
			if err != nil {
				return fmt.Errorf("read columns of %s: %w", table.name, err)
			}
			count, err := mysql.Copy(ctx, tx, source, mysql.Table{Source: sourcePrefix + table.name, Target: pgx.Identifier{schema, table.name},
				Columns: columns, Key: table.key, Condition: table.condition})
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

// clearSchema keeps the list of the downloaded pictures, because many of their servers do not exist any more.
func clearSchema(ctx context.Context, tx pgx.Tx, schema string) error {
	if _, err := tx.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize()); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname = $1 AND tablename <> $2", schema, imagesTable)
	if err != nil {
		return err
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, table := range tables {
		if _, err := tx.Exec(ctx, "DROP TABLE "+pgx.Identifier{schema, table}.Sanitize()+" CASCADE"); err != nil {
			return err
		}
	}
	return nil
}

func readColumns(ctx context.Context, source mysql.Source, table string) ([]mysql.Column, error) {
	var rows bytes.Buffer
	err := source(ctx, "SELECT column_name, data_type FROM information_schema.columns WHERE table_schema = database() AND table_name = '"+
		sourcePrefix+table+"' ORDER BY ordinal_position", &rows)
	if err != nil {
		return nil, err
	}
	var columns []mysql.Column
	lines := bufio.NewScanner(&rows)
	for lines.Scan() {
		name, kind, ok := strings.Cut(lines.Text(), "\t")
		if !ok {
			return nil, fmt.Errorf("unknown answer %q", lines.Text())
		}
		if !slices.Contains(secretColumns, name) {
			columns = append(columns, mysql.Column{Name: name, Type: columnType(kind)})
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
