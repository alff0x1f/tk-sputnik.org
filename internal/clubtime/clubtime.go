// Package clubtime gives the time in Ufa, where the club is.
package clubtime

import (
	"fmt"
	"time"
)

var monthNames = [...]string{"янв", "фев", "мар", "апр", "мая", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"}

// Zone is fixed, so it does not need the time zone database, which the production image does not have.
var Zone = time.FixedZone("Asia/Yekaterinburg", 5*60*60)

func Now() time.Time { return time.Now().In(Zone) }

// FormatDate does not change the time zone of the argument.
func FormatDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), monthNames[t.Month()-1], t.Year())
}
