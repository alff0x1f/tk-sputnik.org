package events

import (
	"net/http"
	"time"

	"github.com/a-h/templ"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

const (
	weekDays = 7
	maxLanes = 3
)

type monthView struct {
	month, today time.Time
	member       bool
	weeks        []week
	groups       []dayGroup
}

// week is a row of the grid.
type week struct {
	days [weekDays]gridDay
	bars []bar
}

type gridDay struct {
	date    time.Time
	outside bool
	// first is the first event of the day in the list. It is nil for a day without events.
	first *Event
	// hidden are the events without a bar.
	hidden []Event
}

// bar is the part of an event in one week. The column is from 1 to 7, and the lane is from 1 to maxLanes.
type bar struct {
	event              Event
	column, days, lane int
	// before and after tell if the event continues in the adjacent weeks.
	before, after bool
}

// dayGroup has the events of the list that start on the same day.
type dayGroup struct {
	date   time.Time
	events []Event
}

func (h handler) month(w http.ResponseWriter, r *http.Request) {
	today := clubtime.Today()
	month, err := clubtime.ParseMonth(r.URL.Query().Get("month"), today)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user, member := auth.CurrentUser(r.Context())
	first, last := gridRange(month)
	events, err := Between(r.Context(), h.db, user.ID, first, last)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(monthPage(monthView{
		month:  month,
		today:  today,
		member: member,
		weeks:  newGrid(month, events),
		groups: newList(month, events),
	})).ServeHTTP(w, r)
}

// gridRange returns the first and the last day of the full weeks that the month touches.
func gridRange(month time.Time) (first, last time.Time) {
	return clubtime.WeekStart(month), clubtime.WeekStart(lastDay(month)).AddDate(0, 0, weekDays-1)
}

func lastDay(month time.Time) time.Time { return month.AddDate(0, 1, -1) }

// newGrid needs the events in the order from Between.
func newGrid(month time.Time, events []Event) []week {
	first, last := gridRange(month)
	var weeks []week
	for monday := first; !monday.After(last); monday = monday.AddDate(0, 0, weekDays) {
		weeks = append(weeks, newWeek(monday, month, events))
	}
	return weeks
}

func newWeek(monday, month time.Time, events []Event) week {
	var w week
	for i := range w.days {
		date := monday.AddDate(0, 0, i)
		w.days[i] = gridDay{date: date, outside: date.Month() != month.Month()}
	}
	sunday := w.days[weekDays-1].date
	// busy has the last taken day of each lane, counted from Monday.
	busy := [maxLanes]int{-1, -1, -1}
	for _, e := range events {
		if !e.Covers(monday, sunday) {
			continue
		}
		from, to := max(0, daysBetween(monday, e.FirstDay)), min(weekDays-1, daysBetween(monday, e.LastDay))
		lane := 0
		for lane < maxLanes && busy[lane] >= from {
			lane++
		}
		for i := from; i <= to; i++ {
			day := &w.days[i]
			if day.first == nil {
				day.first = &e
			}
			if lane == maxLanes {
				day.hidden = append(day.hidden, e)
			}
		}
		if lane == maxLanes {
			continue
		}
		busy[lane] = to
		w.bars = append(w.bars, bar{event: e, column: from + 1, days: to - from + 1, lane: lane + 1,
			before: e.FirstDay.Before(monday), after: e.LastDay.After(sunday)})
	}
	return w
}

func daysBetween(from, to time.Time) int { return int(to.Sub(from) / (24 * time.Hour)) }

// newList needs the events in the order from Between. It skips the events that are only in the adjacent months.
func newList(month time.Time, events []Event) []dayGroup {
	var groups []dayGroup
	for _, e := range events {
		if !e.Covers(month, lastDay(month)) {
			continue
		}
		if len(groups) == 0 || !groups[len(groups)-1].date.Equal(e.FirstDay) {
			groups = append(groups, dayGroup{date: e.FirstDay})
		}
		group := &groups[len(groups)-1]
		group.events = append(group.events, e)
	}
	return groups
}

// ListURL returns the address of the event in the list of the month.
// If the event is not in this month, it is the month of its first day.
func ListURL(month time.Time, e Event) string {
	if !e.Covers(month, lastDay(month)) {
		month = e.FirstDay
	}
	return monthURL(month) + "#" + anchor(e.ID)
}
