package home

import (
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
	"github.com/alff0x1f/tk-sputnik.org/internal/events"
)

type calendar struct {
	title      string
	prev, next string
	// weeks start on Monday.
	weeks [][7]calendarDay
}

type calendarDay struct {
	// number is zero for a cell outside the month.
	number int
	date   time.Time
	today  bool
	// events is the address of the first event of the day, or empty.
	events string
}

// newCalendar needs the first day of the month, and its events in the order from events.Between.
func newCalendar(month, today time.Time, inMonth []events.Event) calendar {
	c := calendar{
		title: clubtime.FormatMonth(month),
		prev:  month.AddDate(0, -1, 0).Format(clubtime.MonthFormat),
		next:  month.AddDate(0, 1, 0).Format(clubtime.MonthFormat),
	}
	last := month.AddDate(0, 1, -1)
	for monday := clubtime.WeekStart(month); !monday.After(last); monday = monday.AddDate(0, 0, 7) {
		var week [7]calendarDay
		for i := range week {
			date := monday.AddDate(0, 0, i)
			if date.Month() != month.Month() {
				continue
			}
			week[i] = calendarDay{number: date.Day(), date: date, today: date.Equal(today)}
			for _, e := range inMonth {
				if e.Covers(date, date) {
					week[i].events = events.ListURL(month, e)
					break
				}
			}
		}
		c.weeks = append(c.weeks, week)
	}
	return c
}
