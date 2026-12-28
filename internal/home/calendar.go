package home

import (
	"strconv"
	"time"
)

const monthFormat = "2006-01"

var monthNames = [...]string{"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"}

type calendar struct {
	title      string
	prev, next string
	// weeks start on Monday. Zero is a cell outside the month.
	weeks [][7]int
	// today is zero when the calendar shows another month.
	today int
}

func newCalendar(month, today time.Time) calendar {
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	c := calendar{
		title: monthNames[first.Month()-1] + " " + strconv.Itoa(first.Year()),
		prev:  first.AddDate(0, -1, 0).Format(monthFormat),
		next:  first.AddDate(0, 1, 0).Format(monthFormat),
	}
	if today.Year() == first.Year() && today.Month() == first.Month() {
		c.today = today.Day()
	}
	offset := (int(first.Weekday()) + 6) % 7
	days := first.AddDate(0, 1, -1).Day()
	c.weeks = make([][7]int, (offset+days+6)/7)
	for day := 1; day <= days; day++ {
		cell := offset + day - 1
		c.weeks[cell/7][cell%7] = day
	}
	return c
}
