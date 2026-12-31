package clubtime

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestTodayChangesAtMidnightInUfa(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(time.Until(time.Date(2026, 12, 31, 18, 59, 59, 0, time.UTC)))
		if got := Today().Format(time.DateTime); got != "2026-12-31 00:00:00" {
			t.Errorf("before midnight: %s", got)
		}
		time.Sleep(time.Second)
		if got := Today().Format(time.DateTime); got != "2027-01-01 00:00:00" {
			t.Errorf("at midnight: %s", got)
		}
	})
}

func TestFormatMomentUsesTheOffsetOfThatDate(t *testing.T) {
	for _, test := range []struct{ utc, want string }{
		{"2010-01-15T12:00:00Z", "15 янв 2010, 17:00"},
		{"2010-07-15T12:00:00Z", "15 июл 2010, 18:00"},
		{"2014-04-03T18:01:16Z", "4 апр 2014, 00:01"},
		{"2014-12-15T12:00:00Z", "15 дек 2014, 17:00"},
		{"2026-07-15T12:00:00Z", "15 июл 2026, 17:00"},
	} {
		moment, err := time.Parse(time.RFC3339, test.utc)
		if err != nil {
			t.Fatal(err)
		}
		if got := FormatMoment(moment); got != test.want {
			t.Errorf("%s: got %q, want %q", test.utc, got, test.want)
		}
	}
}
