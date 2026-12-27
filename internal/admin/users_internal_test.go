package admin

import (
	"testing"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

func TestFormatVisit(t *testing.T) {
	// It is still December 31 in UTC.
	today := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC).In(clubtime.Zone)
	day := func(year int, month time.Month, day int) *time.Time {
		date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		return &date
	}
	tests := []struct {
		visit *time.Time
		want  string
	}{
		{nil, "—"},
		{day(2027, 1, 1), "сегодня"},
		{day(2026, 12, 31), "вчера"},
		{day(2026, 12, 30), "30 дек 2026"},
		{day(2026, 5, 9), "9 мая 2026"},
	}
	for _, tt := range tests {
		if got := formatVisit(tt.visit, today); got != tt.want {
			t.Errorf("visit %v: %q, want %q", tt.visit, got, tt.want)
		}
	}
}
