// Command phpbb-copy copies the old forum from a MySQL container into the schema «phpbb» of PostgreSQL.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/mysql"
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

	return phpbb.Copy(ctx, pool, phpbb.Schema, mysql.Docker(container, database, user, password), os.DirFS(avatars), os.Stdout)
}
