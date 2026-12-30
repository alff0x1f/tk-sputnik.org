// Command wordpress-copy copies the articles of the old club site from a MySQL container into the schema «wordpress»
// of PostgreSQL and saves their images.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/mysql"
	"github.com/alff0x1f/tk-sputnik.org/internal/wordpress"
)

func main() {
	home, _ := os.UserHomeDir()
	container := flag.String("container", "sputnik-wordpress-db", "Docker container with MySQL")
	database := flag.String("database", "wordpress", "MySQL database")
	user := flag.String("user", "root", "MySQL user")
	password := flag.String("password", "", "MySQL password")
	uploads := flag.String("uploads", filepath.Join(home, "src/veloufa/www/wordpress/wp-content/uploads"), "uploads directory of the old site")
	files := flag.String("files", "wordpress-files", "directory for the images and the documents")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "wordpress-copy: лишний аргумент «%s»\n", flag.Arg(0))
		os.Exit(2)
	}
	if err := run(mysql.Docker(*container, *database, *user, *password), *uploads, *files); err != nil {
		fmt.Fprintln(os.Stderr, "wordpress-copy:", err)
		os.Exit(1)
	}
}

func run(source mysql.Source, uploads, files string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	address := os.Getenv("DATABASE_URL")
	if address == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}
	if _, err := os.Stat(uploads); err != nil {
		return fmt.Errorf("uploads directory: %w", err)
	}
	pool, err := db.Open(ctx, address)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	if err := wordpress.Copy(ctx, pool, wordpress.Schema, source, os.Stdout); err != nil {
		return err
	}
	return wordpress.Files(ctx, pool, wordpress.Schema, os.DirFS(uploads), files, http.DefaultClient, os.Stdout)
}
