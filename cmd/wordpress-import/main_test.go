package main

import (
	"cmp"
	"errors"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/wordpress"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		args       string
		trial, bad bool
		files      string
	}{
		{args: ""},
		{args: "-trial -files /files", trial: true, files: "/files"},
		{args: "-trial", trial: true},
		{args: "--trial", trial: true},
		{args: "trial", bad: true},
		{args: "-trial now", bad: true},
	} {
		options, err := parseArgs(strings.Fields(test.args))
		files := cmp.Or(test.files, "wordpress-files")
		isWrong := options.Trial != test.trial || options.FilesDir != files || options.Schema != "wordpress"
		if (err != nil) != test.bad || err == nil && isWrong {
			t.Errorf("%q: options %+v, error %v", test.args, options, err)
		}
	}
}

// fullDisk has space for the title of a trial, but not for the report.
type fullDisk struct{}

func (fullDisk) Write(p []byte) (int, error) {
	if strings.Contains(string(p), "Новые авторы") {
		return 0, errors.New("no space left")
	}
	return len(p), nil
}

func TestPrintReportFails(t *testing.T) {
	t.Parallel()
	for trial, want := range map[bool]string{true: "ничего не сохранил", false: "Импорт сохранён"} {
		err := printReport(fullDisk{}, &wordpress.Report{}, trial)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("trial %t: error %v, want %q", trial, err, want)
		}
	}
}
