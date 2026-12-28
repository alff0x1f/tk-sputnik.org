package home

import (
	"testing"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

func TestNewCalendar(t *testing.T) {
	date := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 12, 0, 0, 0, clubtime.Zone)
	}
	tests := []struct {
		name              string
		month, today      time.Time
		title, prev, next string
		weeks, firstCell  int
		todayDay          int
	}{
		{"current month", date(2026, 12, 31), date(2026, 12, 31), "Декабрь 2026", "2026-11", "2027-01", 5, 1, 31},
		{"starts on Sunday", date(2026, 11, 1), date(2026, 12, 1), "Ноябрь 2026", "2026-10", "2026-12", 6, 6, 0},
		{"four full weeks", date(2027, 2, 1), date(2026, 2, 1), "Февраль 2027", "2027-01", "2027-03", 4, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCalendar(tt.month, tt.today)
			if c.title != tt.title || c.prev != tt.prev || c.next != tt.next || c.today != tt.todayDay {
				t.Errorf("unexpected calendar %+v", c)
			}
			if len(c.weeks) != tt.weeks {
				t.Fatalf("%d weeks, want %d", len(c.weeks), tt.weeks)
			}
			if c.weeks[0][tt.firstCell] != 1 {
				t.Errorf("day 1 is not in cell %d: %v", tt.firstCell, c.weeks[0])
			}
		})
	}
}
