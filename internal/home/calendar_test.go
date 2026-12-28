package home

import (
	"testing"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/events"
)

func date(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestNewCalendar(t *testing.T) {
	tests := []struct {
		name              string
		month, today      time.Time
		title, prev, next string
		weeks, firstCell  int
		todayNumber       int
	}{
		{"current month", date(2026, 12, 1), date(2026, 12, 31), "Декабрь 2026", "2026-11", "2027-01", 5, 1, 31},
		{"starts on Sunday", date(2026, 11, 1), date(2026, 12, 1), "Ноябрь 2026", "2026-10", "2026-12", 6, 6, 0},
		{"four full weeks", date(2027, 2, 1), date(2026, 2, 1), "Февраль 2027", "2027-01", "2027-03", 4, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newCalendar(tt.month, tt.today, nil)
			if c.title != tt.title || c.prev != tt.prev || c.next != tt.next {
				t.Errorf("unexpected calendar %+v", c)
			}
			if len(c.weeks) != tt.weeks {
				t.Fatalf("%d weeks, want %d", len(c.weeks), tt.weeks)
			}
			if c.weeks[0][tt.firstCell].number != 1 {
				t.Errorf("day 1 is not in cell %d: %v", tt.firstCell, c.weeks[0])
			}
			today := 0
			for _, week := range c.weeks {
				for _, day := range week {
					if day.today {
						today = day.number
					}
				}
			}
			if today != tt.todayNumber {
				t.Errorf("today is %d, want %d", today, tt.todayNumber)
			}
		})
	}
}

func TestCalendarEvents(t *testing.T) {
	c := newCalendar(date(2027, 1, 1), date(2026, 12, 28), []events.Event{
		{ID: 1, FirstDay: date(2026, 12, 30), LastDay: date(2027, 1, 2)},
		{ID: 2, FirstDay: date(2027, 1, 2), LastDay: date(2027, 1, 2)},
		{ID: 3, FirstDay: date(2027, 1, 30), LastDay: date(2027, 2, 3)},
	})
	want := map[int]string{1: "1", 2: "1", 30: "3", 31: "3"}
	for _, week := range c.weeks {
		for _, day := range week {
			address := ""
			if id := want[day.number]; id != "" {
				address = "/events/?month=2027-01#event-" + id
			}
			if day.events != address {
				t.Errorf("day %d opens %q, want %q", day.number, day.events, address)
			}
		}
	}
}
