package main

import (
	"cmp"
	"errors"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		args, files, images string
		trial, bad          bool
	}{
		{args: ""},
		{args: "-trial", trial: true},
		{args: "--trial", trial: true},
		{args: "-files /files -trial", files: "/files", trial: true},
		{args: "-images /images", images: "/images"},
		{args: "trial", bad: true},
		{args: "-trial now", bad: true},
	} {
		options, err := parseArgs(strings.Fields(test.args))
		if (err != nil) != test.bad || err == nil && options.Trial != test.trial {
			t.Errorf("%q: trial %t, error %v", test.args, options.Trial, err)
		}
		if want := cmp.Or(test.files, "../django/media/forum/attachments"); options.FilesDir != want {
			t.Errorf("%q: directory %q, want %q", test.args, options.FilesDir, want)
		}
		if want := cmp.Or(test.images, "phpbb-files"); options.ImagesDir != want {
			t.Errorf("%q: directory of the pictures %q, want %q", test.args, options.ImagesDir, want)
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
