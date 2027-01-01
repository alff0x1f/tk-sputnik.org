// Command phpbb-images downloads the pictures of the old forum that are on other servers.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

func main() {
	options := phpbb.ImagesOptions{Schema: phpbb.Schema, Client: phpbb.NewClient()}
	flag.StringVar(&options.FilesDir, "files", "../django/media/forum/attachments", "directory with the attachments of the old forum")
	home, _ := os.UserHomeDir()
	flag.StringVar(&options.SiteDir, "site", filepath.Join(home, "src/veloufa/www/wordpress"), "directory with the files of the old site, empty to use only the network")
	flag.StringVar(&options.ImagesDir, "images", "phpbb-files", "directory for the pictures")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "phpbb-images: лишний аргумент «%s»\n", flag.Arg(0))
		os.Exit(2)
	}
	err := run(options)
	if errors.Is(err, context.Canceled) {
		err = errors.New("остановлено. Всё скачанное сохранено, следующий запуск скачает остальное")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "phpbb-images:", err)
		os.Exit(1)
	}
}

func run(options phpbb.ImagesOptions) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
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
	return phpbb.Images(ctx, pool, options, os.Stdout)
}
