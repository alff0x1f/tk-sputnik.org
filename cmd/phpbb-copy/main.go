// Command phpbb-copy copies the old forum from a MySQL container into the schema «phpbb» of PostgreSQL.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"

	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

func main() {
	container := flag.String("container", "infra-phpbb_db-1", "Docker container with MySQL")
	database := flag.String("database", "phpbb", "MySQL database")
	user := flag.String("user", "dev", "MySQL user")
	password := flag.String("password", "dev", "MySQL password")
	avatars := flag.String("avatars", "../django/media/forum/avatars", "directory with the avatar files")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "phpbb-copy: лишний аргумент «%s»\n", flag.Arg(0))
		os.Exit(2)
	}
	if err := run(*container, *database, *user, *password, *avatars); err != nil {
		fmt.Fprintln(os.Stderr, "phpbb-copy:", err)
		os.Exit(1)
	}
}

func run(container, database, user, password, avatars string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	address := os.Getenv("DATABASE_URL")
	if address == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}
	pool, err := db.Open(ctx, address)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	source := func(ctx context.Context, query string, w io.Writer) error {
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
	return phpbb.Copy(ctx, pool, phpbb.Schema, source, os.DirFS(avatars), os.Stdout)
}
