package clubtime

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestTodayChangesAtMidnightInUfa(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(time.Until(time.Date(2026, 12, 31, 18, 59, 59, 0, time.UTC)))
		if got := Today().Format(time.DateTime); got != "2026-12-31 00:00:00" {
			t.Errorf("before midnight: %s", got)
		}
		time.Sleep(time.Second)
		if got := Today().Format(time.DateTime); got != "2027-01-01 00:00:00" {
			t.Errorf("at midnight: %s", got)
		}
	})
}
