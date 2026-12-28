package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		args       string
		trial, bad bool
	}{
		{args: ""},
		{args: "-trial", trial: true},
		{args: "--trial", trial: true},
		{args: "trial", bad: true},
		{args: "-trial now", bad: true},
	} {
		trial, err := parseArgs(strings.Fields(test.args))
		if trial != test.trial || (err != nil) != test.bad {
			t.Errorf("%q: trial %t, error %v", test.args, trial, err)
		}
	}
}

// fullDisk has space for the title of a trial, but not for the report.
type fullDisk struct{}

func (fullDisk) Write(p []byte) (int, error) {
	if strings.Contains(string(p), "Пользователи") {
		return 0, errors.New("no space left")
	}
	return len(p), nil
}

func TestPrintReportFails(t *testing.T) {
	t.Parallel()
	for trial, want := range map[bool]string{true: "ничего не сохранил", false: "Импорт сохранён"} {
		err := printReport(fullDisk{}, &phpbb.Report{}, trial)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("trial %t: error %v, want %q", trial, err, want)
		}
	}
}
