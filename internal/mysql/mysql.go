// Package mysql copies tables from a MySQL container into PostgreSQL. The commands that copy the old sites use it.
package mysql

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Source runs a query in MySQL and writes the rows in the format of «mysql --batch».
type Source func(ctx context.Context, query string, w io.Writer) error

// Docker reads from a database in a container on this computer.
func Docker(container, database, user, password string) Source {
	return func(ctx context.Context, query string, w io.Writer) error {
		var message bytes.Buffer
		cmd := exec.CommandContext(ctx, "docker", "exec", "--env", "MYSQL_PWD", container, "mysql", "--user="+user, //nolint:gosec // the developer sets the arguments
			"--default-character-set=utf8mb4", "--batch", "--skip-column-names", "--quick", "--execute="+query, database)
		cmd.Env = append(os.Environ(), "MYSQL_PWD="+password)
		cmd.Stdout, cmd.Stderr = w, &message
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("mysql: %w: %s", err, strings.TrimSpace(message.String()))
		}
		return nil
	}
}

// Column is a column with its type in PostgreSQL.
type Column struct{ Name, Type string }

// Table tells what to copy. An empty condition takes all rows.
type Table struct {
	// Source is the name in MySQL.
	Source string
	// Target is the name in PostgreSQL.
	Target         pgx.Identifier
	Columns        []Column
	Key, Condition string
}

// Copy creates the target table and returns the number of its rows.
func Copy(ctx context.Context, tx pgx.Tx, source Source, table Table) (int64, error) {
	target := table.Target.Sanitize()
	var definitions, names []string
	for _, c := range table.Columns {
		definitions = append(definitions, pgx.Identifier{c.Name}.Sanitize()+" "+c.Type)
		names = append(names, "`"+c.Name+"`")
	}
	if _, err := tx.Exec(ctx, "CREATE TABLE "+target+" ("+strings.Join(definitions, ", ")+", PRIMARY KEY ("+table.Key+"))"); err != nil {
		return 0, fmt.Errorf("create table: %w", err)
	}
	query := "SELECT " + strings.Join(names, ", ") + " FROM " + table.Source
	if table.Condition != "" {
		query += " WHERE " + table.Condition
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
