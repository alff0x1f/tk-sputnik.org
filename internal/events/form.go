package events

import (
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	maxLineLength        = 80
	maxDescriptionLength = 1000
	maxDays              = 60

	visibleToAll     = "all"
	visibleToMembers = "members"
)

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// form keeps the values as the person typed them.
type form struct {
	eventType, title, place, description string
	firstDay, lastDay, startTime         string
	visibility                           string
	errors                               ui.FormErrors
}

func emptyForm(first time.Time) form {
	return form{eventType: eventTypes[0].key, firstDay: first.Format(time.DateOnly), visibility: visibleToAll}
}

func formOf(e Event) form {
	f := form{eventType: e.Type, title: e.Title, place: e.Place, description: e.Description,
		firstDay: e.FirstDay.Format(time.DateOnly), startTime: e.StartTime, visibility: visibleToAll}
	if !e.LastDay.Equal(e.FirstDay) {
		f.lastDay = e.LastDay.Format(time.DateOnly)
	}
	if e.MembersOnly {
		f.visibility = visibleToMembers
	}
	return f
}

func readForm(values url.Values) form {
	text := func(name string) string { return strings.TrimSpace(db.CleanText(values.Get(name))) }
	return form{
		eventType:   text("type"),
		title:       text("title"),
		place:       text("place"),
		description: lineBreaks.Replace(text("description")),
		firstDay:    text("first_day"),
		lastDay:     text("last_day"),
		startTime:   text("start_time"),
		visibility:  text("visibility"),
	}
}

// validate fills the errors. The event is correct only if there are none.
// The first day cannot be before notBefore. A zero notBefore means no limit.
func (f *form) validate(notBefore time.Time) Event {
	f.errors = ui.FormErrors{}
	event := Event{Type: f.eventType, Title: f.title, Place: f.place, Description: f.description,
		MembersOnly: f.visibility == visibleToMembers}
	if typeName(f.eventType) == "" {
		f.errors["type"] = "Выберите тип события"
	}
	if f.visibility != visibleToAll && f.visibility != visibleToMembers {
		f.errors["visibility"] = "Выберите, кто видит событие"
	}
	f.checkLine("title", f.title, "Введите название")
	f.checkLine("place", f.place, "Введите место встречи")
	if utf8.RuneCountInString(f.description) > maxDescriptionLength {
		f.errors["description"] = fmt.Sprintf("Описание не может быть длиннее %d символов", maxDescriptionLength)
	}
	if f.startTime != "" {
		start, err := time.Parse("15:04", f.startTime)
		if err != nil {
			f.errors["start_time"] = "Введите время, например 07:30"
		}
		event.StartTime = start.Format("15:04")
	}
	event.FirstDay, event.LastDay = f.checkDays(notBefore)
	return event
}

func (f *form) checkLine(name, value, emptyMessage string) {
	if value == "" {
		f.errors[name] = emptyMessage
	} else if utf8.RuneCountInString(value) > maxLineLength {
		f.errors[name] = fmt.Sprintf("Можно не больше %d символов", maxLineLength)
	}
}

func (f *form) checkDays(notBefore time.Time) (first, last time.Time) {
	first, firstErr := time.Parse(time.DateOnly, f.firstDay)
	switch {
	case f.firstDay == "":
		f.errors["first_day"] = "Выберите первый день"
	case firstErr != nil:
		f.errors["first_day"] = "Такой даты нет"
	case first.Before(notBefore):
		f.errors["first_day"] = "Новое событие не может начаться в прошлом"
	}
	if f.lastDay == "" {
		return first, first
	}
	last, err := time.Parse(time.DateOnly, f.lastDay)
	switch {
	case err != nil:
		f.errors["last_day"] = "Такой даты нет"
	case firstErr != nil:
	case last.Before(first):
		f.errors["last_day"] = "Последний день не может быть раньше первого"
	case last.After(first.AddDate(0, 0, maxDays-1)):
		f.errors["last_day"] = fmt.Sprintf("Событие не может длиться больше %d дней", maxDays)
	}
	return first, last
}
