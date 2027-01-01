// Command phpbb-import moves the old forum from the schema «phpbb» into the tables of the site and prints a report.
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
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

func main() {
	options, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "phpbb-import:", err)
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
func parseArgs(args []string) (phpbb.Options, error) {
	options := phpbb.Options{Schema: phpbb.Schema}
	flags := flag.NewFlagSet("phpbb-import", flag.ContinueOnError)
	flags.BoolVar(&options.Trial, "trial", false, "do the full work and print the report, but save nothing")
	flags.StringVar(&options.FilesDir, "files", "../django/media/forum/attachments", "directory with the attachments of the old forum")
	flags.StringVar(&options.ImagesDir, "images", "phpbb-files", "directory with the pictures from phpbb-images")
	if err := flags.Parse(args); err != nil {
		return options, err
	}
	if flags.NArg() > 0 {
		return options, fmt.Errorf("лишний аргумент «%s», пробный импорт запускает -trial", flags.Arg(0))
	}
	return options, nil
}

func run(options phpbb.Options) (*phpbb.Report, error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	options.MediaDir = cfg.MediaDir
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	return phpbb.Import(ctx, pool, options)
}

func printReport(w io.Writer, report *phpbb.Report, trial bool) error {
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
