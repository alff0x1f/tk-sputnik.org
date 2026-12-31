// Package clubtime gives the time in Ufa, where the club is, and writes dates in Russian.
package clubtime

import (
	"fmt"
	"time"
	_ "time/tzdata" // The production image does not have the time zone database.
)

// MonthFormat is the layout of a month in the page addresses.
const MonthFormat = "2006-01"

var (
	shortMonths = [...]string{"янв", "фев", "мар", "апр", "мая", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"}
	monthTitles = [...]string{"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
		"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"}
	dayMonths = [...]string{"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря"}
)

// Zone is not a fixed offset, because old posts have other offsets: UTC+6 from 2011 to 2014 and in the summers before.
var Zone = mustLoadZone("Asia/Yekaterinburg")

func mustLoadZone(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return zone
}

func Now() time.Time { return time.Now().In(Zone) }

// Today returns the date in Ufa as midnight UTC, the same as dates from the database and from time.Parse.
func Today() time.Time {
	year, month, day := Now().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// FormatDate does not change the time zone of the argument.
func FormatDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), shortMonths[t.Month()-1], t.Year())
}

// FormatMoment returns the date and the time in Ufa, for example «12 июн 2010, 14:05».
func FormatMoment(t time.Time) string {
	t = t.In(Zone)
	return FormatDate(t) + t.Format(", 15:04")
}

// FormatDay returns a date without the year, for example «16 января».
func FormatDay(t time.Time) string {
	return fmt.Sprintf("%d %s", t.Day(), dayMonths[t.Month()-1])
}

// FormatMonth returns the title of a month, for example «Январь 2027».
func FormatMonth(t time.Time) string {
	return fmt.Sprintf("%s %d", monthTitles[t.Month()-1], t.Year())
}

// ParseMonth reads a month from a page address and returns its first day. An empty value means the current month.
func ParseMonth(value string, today time.Time) (time.Time, error) {
	if value == "" {
		return today.AddDate(0, 0, 1-today.Day()), nil
	}
	return time.Parse(MonthFormat, value)
}

// WeekStart returns the Monday of the week.
func WeekStart(day time.Time) time.Time {
	return day.AddDate(0, 0, -(int(day.Weekday())+6)%7)
}
