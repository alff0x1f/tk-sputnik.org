package events

import (
	"fmt"
	"strings"
	"testing"
)

func event(id int64, first, last string) Event {
	return Event{ID: id, FirstDay: day(first), LastDay: day(last)}
}

// describeWeek returns the bars as «id:column+days/lane», and then the hidden events of the days as «day!ids».
func describeWeek(w week) string {
	var parts []string
	for _, b := range w.bars {
		text := fmt.Sprintf("%d:%d+%d/%d", b.event.ID, b.column, b.days, b.lane)
		if b.before {
			text = "<" + text
		}
		if b.after {
			text += ">"
		}
		parts = append(parts, text)
	}
	for _, d := range w.days {
		if len(d.hidden) == 0 {
			continue
		}
		text := fmt.Sprintf("%d!", d.date.Day())
		for _, e := range d.hidden {
			text += fmt.Sprint(e.ID)
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " ")
}

func TestGrid(t *testing.T) {
	tests := []struct {
		name, month string
		events      []Event
		first       string
		weeks       []string
	}{
		{"empty four weeks", "2027-02-01", nil, "2027-02-01", []string{"", "", "", ""}},
		{"across weeks and months", "2027-01-01", []Event{event(1, "2026-12-20", "2027-01-12")}, "2026-12-28",
			[]string{"<1:1+7/1>", "<1:1+7/1>", "<1:1+2/1", "", ""}},
		{"days of the adjacent months", "2027-01-01", []Event{event(1, "2026-12-28", "2026-12-28"), event(2, "2027-01-31", "2027-02-01")},
			"2026-12-28", []string{"1:1+1/1", "", "", "", "2:7+1/1>"}},
		{"three events and a free lane", "2027-02-01", []Event{
			event(1, "2027-02-01", "2027-02-02"), event(2, "2027-02-01", "2027-02-01"), event(3, "2027-02-02", "2027-02-04"), event(4, "2027-02-03", "2027-02-03"),
		}, "2027-02-01", []string{"1:1+2/1 2:1+1/2 3:2+3/2 4:3+1/1", "", "", ""}},
		{"more than three events", "2027-02-01", []Event{
			event(1, "2027-02-05", "2027-02-09"), event(2, "2027-02-06", "2027-02-06"), event(3, "2027-02-06", "2027-02-06"),
			event(4, "2027-02-06", "2027-02-06"), event(5, "2027-02-06", "2027-02-06"), event(6, "2027-02-07", "2027-02-07"),
		}, "2027-02-01", []string{"1:5+3/1> 2:6+1/2 3:6+1/3 6:7+1/2 6!45", "<1:1+2/1", "", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			weeks := newGrid(day(tt.month), tt.events)
			if len(weeks) != len(tt.weeks) {
				t.Fatalf("%d weeks, want %d", len(weeks), len(tt.weeks))
			}
			if !weeks[0].days[0].date.Equal(day(tt.first)) {
				t.Errorf("the grid starts on %s, want %s", weeks[0].days[0].date, tt.first)
			}
			for i, w := range weeks {
				if got := describeWeek(w); got != tt.weeks[i] {
					t.Errorf("week %d: %q, want %q", i, got, tt.weeks[i])
				}
			}
		})
	}
}

func TestListURL(t *testing.T) {
	month := day("2027-01-01")
	for want, e := range map[string]Event{
		"/events/?month=2027-01#event-1": event(1, "2026-12-30", "2027-01-01"),
		"/events/?month=2026-12#event-2": event(2, "2026-12-30", "2026-12-31"),
		"/events/?month=2027-02#event-3": event(3, "2027-02-01", "2027-02-01"),
	} {
		if got := ListURL(month, e); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}
