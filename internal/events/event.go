package events

import (
	"fmt"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

// Event is an event as one person sees it. The fields have the order of the columns in selectEvents.
type Event struct {
	ID          int64
	Type        string
	Title       string
	Place       string
	Description string
	// FirstDay and LastDay are midnight UTC. They are equal for an event of one day.
	FirstDay, LastDay time.Time
	// StartTime is like «07:30», or empty.
	StartTime   string
	MembersOnly bool
	AuthorID    int64
	Author      string
	Going       int
	// Joined tells if the person who looks at the event goes.
	Joined bool
}

var eventTypes = []struct{ key, name string }{
	{"lecture", "Лекция"},
	{"training", "Тренировка"},
	{"competition", "Соревнование"},
	{"hike", "Поход"},
	{"other", "Другое"},
}

// typeName returns an empty string for an unknown type.
func typeName(key string) string {
	for _, t := range eventTypes {
		if t.key == key {
			return t.name
		}
	}
	return ""
}

// URL returns the address of the event page.
func (e Event) URL() string { return eventURL(e.ID) }

func (e Event) ended(today time.Time) bool { return e.LastDay.Before(today) }

// Covers tells if the event has at least one day in the period.
func (e Event) Covers(first, last time.Time) bool {
	return !e.FirstDay.After(last) && !e.LastDay.Before(first)
}

func (e Event) canEdit(user auth.User) bool { return user.ID == e.AuthorID || user.IsAdmin() }

// When returns the dates and the time, for example «16–18 января 2027, 07:30».
func (e Event) When() string {
	first, last := e.FirstDay, e.LastDay
	text := fmt.Sprintf("%s %d", clubtime.FormatDay(last), last.Year())
	switch {
	case first.Equal(last):
	case first.Year() != last.Year():
		text = fmt.Sprintf("%s %d – %s", clubtime.FormatDay(first), first.Year(), text)
	case first.Month() != last.Month():
		text = clubtime.FormatDay(first) + " – " + text
	default:
		text = fmt.Sprintf("%d–%s", first.Day(), text)
	}
	if e.StartTime != "" {
		text += ", " + e.StartTime
	}
	return text
}
