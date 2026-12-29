// Command wordpress-import moves the old club site from the schema «wordpress» into the tables of the site and prints a report.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/alff0x1f/tk-sputnik.org/internal/config"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/wordpress"
)

func main() {
	options, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "wordpress-import:", err)
		os.Exit(2)
	}
	report, err := run(options)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Импорт не выполнен, база не изменилась:", err)
		os.Exit(1)
	}
	if err := printReport(os.Stdout, report, options.Trial); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// parseArgs refuses unknown words, because «trial» without a dash must not start a real import.
func parseArgs(args []string) (wordpress.Options, error) {
	options := wordpress.Options{Schema: wordpress.Schema}
	flags := flag.NewFlagSet("wordpress-import", flag.ContinueOnError)
	flags.BoolVar(&options.Trial, "trial", false, "do the full work and print the report, but save nothing")
	flags.StringVar(&options.FilesDir, "files", "wordpress-files", "directory of the files from wordpress-copy")
	if err := flags.Parse(args); err != nil {
		return options, err
	}
	if flags.NArg() > 0 {
		return options, fmt.Errorf("лишний аргумент «%s», пробный импорт запускает -trial", flags.Arg(0))
	}
	return options, nil
}

func run(options wordpress.Options) (*wordpress.Report, error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	options.MediaDir = cfg.MediaDir
	if options.Mapping, err = wordpress.ReadMapping(); err != nil {
		return nil, fmt.Errorf("read the mapping: %w", err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	return wordpress.Import(ctx, pool, options)
}

func printReport(w io.Writer, report *wordpress.Report, trial bool) error {
	title, result := "", "Импорт сохранён в базе"
	if trial {
		title, result = "Пробный импорт: ничего не сохранено.\n\n", "Пробный импорт ничего не сохранил"
	}
	_, err := io.WriteString(w, title)
	if err == nil {
		err = report.Write(w)
	}
	if err != nil {
		return fmt.Errorf("%s, но отчёт не записан: %w", result, err)
	}
	return nil
}
