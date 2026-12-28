package events

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

func day(value string) time.Time {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		panic(err)
	}
	return date
}

func values(changes ...string) url.Values {
	v := url.Values{"type": {"hike"}, "title": {"Таганай"}, "place": {"Вокзал"}, "first_day": {"2027-01-16"}, "visibility": {"all"}}
	for change := range slices.Chunk(changes, 2) {
		v.Set(change[0], change[1])
	}
	return v
}

func TestValidate(t *testing.T) {
	today := day("2027-01-16")
	tests := []struct {
		name      string
		values    url.Values
		notBefore time.Time
		wrong     string
	}{
		{"required fields only", values(), today, ""},
		{"no type", values("type", ""), today, "type"},
		{"unknown type", values("type", "party"), today, "type"},
		{"no visibility", values("visibility", ""), today, "visibility"},
		{"title of spaces", values("title", " \t "), today, "title"},
		{"title of 80", values("title", strings.Repeat("ы", 80)), today, ""},
		{"title of 81", values("title", strings.Repeat("ы", 81)), today, "title"},
		{"place of spaces", values("place", "  "), today, "place"},
		{"place of 80", values("place", strings.Repeat("ы", 80)), today, ""},
		{"place of 81", values("place", strings.Repeat("ы", 81)), today, "place"},
		{"description of 1000 with line breaks", values("description", strings.Repeat("ы\r\n", 499)+"ыы"), today, ""},
		{"description of 1001", values("description", strings.Repeat("ы\r\n", 500)+"ы"), today, "description"},
		{"no first day", values("first_day", ""), today, "first_day"},
		{"unknown first day", values("first_day", "2027-02-30"), today, "first_day"},
		{"yesterday", values("first_day", "2027-01-15"), today, "first_day"},
		{"yesterday without a limit", values("first_day", "2027-01-15"), time.Time{}, ""},
		{"unknown last day", values("last_day", "x"), today, "last_day"},
		{"last day before the first", values("last_day", "2027-01-15"), today, "last_day"},
		{"the same last day", values("last_day", "2027-01-16"), today, ""},
		{"60 days", values("last_day", "2027-03-16"), today, ""},
		{"61 days", values("last_day", "2027-03-17"), today, "last_day"},
		{"time", values("start_time", "07:30"), today, ""},
		{"wrong time", values("start_time", "25:00"), today, "start_time"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := readForm(tt.values)
			f.validate(tt.notBefore)
			if tt.wrong == "" && len(f.errors) != 0 || tt.wrong != "" && (len(f.errors) != 1 || f.errors[tt.wrong] == "") {
				t.Errorf("errors %v, want only %q", f.errors, tt.wrong)
			}
		})
	}
}

func TestNewEventAtMidnightInUfa(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		accepts := func(first string) bool {
			f := readForm(values("first_day", first))
			f.validate(clubtime.Today())
			return len(f.errors) == 0
		}
		time.Sleep(time.Until(time.Date(2027, 1, 16, 18, 59, 59, 0, time.UTC)))
		if !accepts("2027-01-16") || accepts("2027-01-15") {
			t.Error("wrong limit one second before midnight")
		}
		time.Sleep(time.Second)
		if !accepts("2027-01-17") || accepts("2027-01-16") {
			t.Error("wrong limit at midnight")
		}
	})
}

func TestWhen(t *testing.T) {
	tests := []struct{ first, last, time, want string }{
		{"2027-01-16", "2027-01-16", "", "16 января 2027"},
		{"2027-01-16", "2027-01-18", "07:30", "16–18 января 2027, 07:30"},
		{"2027-01-30", "2027-02-02", "", "30 января – 2 февраля 2027"},
		{"2026-12-30", "2027-01-02", "", "30 декабря 2026 – 2 января 2027"},
	}
	for _, tt := range tests {
		e := Event{FirstDay: day(tt.first), LastDay: day(tt.last), StartTime: tt.time}
		if got := e.When(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
