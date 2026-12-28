// Command phpbb-import moves the old forum from the schema «phpbb» into the tables of the site and prints a report.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

func main() {
	trial := flag.Bool("trial", false, "do the full work and print the report, but save nothing")
	flag.Parse()
	if err := run(*trial); err != nil {
		fmt.Fprintln(os.Stderr, "Импорт не выполнен, база не изменилась:", err)
		os.Exit(1)
	}
}

func run(trial bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	address := os.Getenv("DATABASE_URL")
	if address == "" {
		return errors.New("DATABASE_URL is not set")
	}
	pool, err := db.Open(ctx, address)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	report, err := phpbb.Import(ctx, pool, phpbb.Schema, trial)
	if err != nil {
		return err
	}
	if trial {
		fmt.Print("Пробный импорт: ничего не сохранено.\n\n")
	}
	if err := report.Write(os.Stdout); err != nil {
		// The import is already in the database.
		fmt.Fprintln(os.Stderr, "print the report:", err)
	}
	return nil
}
