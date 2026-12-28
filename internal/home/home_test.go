package home_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

var upcomingTitle = regexp.MustCompile(`(?s)class="upcoming-event[^>]*>\s*<strong>([^<]*)</strong>`)

func upcoming(body string) string {
	var titles []string
	for _, match := range upcomingTitle.FindAllStringSubmatch(body, -1) {
		titles = append(titles, match[1])
	}
	return strings.Join(titles, ", ")
}

func TestHome(t *testing.T) {
	pool, address := apptest.Start(t)
	member := apptest.Register(t, address, "member")
	guest := apptest.NewBrowser(t, address)
	if _, body := guest.Get("/"); !strings.Contains(body, "<h1>Главная</h1>") || !strings.Contains(body, "Событий пока нет.") {
		t.Error("wrong page without events")
	}
	if _, body := guest.Get("/?month=2027-01"); !strings.Contains(body, "Январь 2027") {
		t.Error("the selected month is not open")
	}
	if resp, _ := guest.Get("/?month=2027-13"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("wrong month: status %d", resp.StatusCode)
	}

	today := clubtime.Today()
	insert := func(title string, first, last int, membersOnly, deleted bool) (id int64) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), `INSERT INTO events (author_id, type, title, place, description, starts_on, ends_on, members_only, deleted_at)
			SELECT id, 'hike', $1, 'Вокзал', '', $2, $3, $4, CASE WHEN $5 THEN now() END FROM users RETURNING id`,
			title, today.AddDate(0, 0, first), today.AddDate(0, 0, last), membersOnly, deleted).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	insert("Прошло", -2, -1, false, false)
	insert("Четвёртое", 9, 9, false, false)
	insert("Скоро", 5, 5, false, false)
	insert("Идёт", -3, 0, false, false)
	insert("Далеко", 7, 8, false, false)
	insert("Удалено", 1, 1, false, true)
	secret := insert("Тайна", 40, 40, true, false)

	if _, body := guest.Get("/"); upcoming(body) != "Идёт, Скоро, Далеко" {
		t.Errorf("a guest sees %q", upcoming(body))
	}
	month := today.AddDate(0, 0, 40).Format(clubtime.MonthFormat)
	link := fmt.Sprintf("/events/?month=%s#event-%d", month, secret)
	if _, body := member.Get("/?month=" + month); !strings.Contains(body, link) {
		t.Errorf("a member does not see %s", link)
	}
	if _, body := guest.Get("/?month=" + month); strings.Contains(body, link) {
		t.Errorf("a guest sees %s", link)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE events SET starts_on = $1, ends_on = $1 WHERE title = 'Тайна'", today.AddDate(0, 0, 1)); err != nil {
		t.Fatal(err)
	}
	if _, body := member.Get("/"); upcoming(body) != "Идёт, Тайна, Скоро" {
		t.Errorf("a member sees %q", upcoming(body))
	}
	if _, body := guest.Get("/"); strings.Contains(body, "Тайна") || strings.Contains(body, "Удалено") {
		t.Error("a guest sees a hidden event")
	}
	if _, err := pool.Exec(t.Context(), "UPDATE events SET deleted_at = now()"); err != nil {
		t.Fatal(err)
	}
	if _, body := member.Get("/"); upcoming(body) != "" || strings.Contains(body, "#event-") {
		t.Error("a member sees a deleted event")
	}
	if _, err := pool.Exec(t.Context(), "ALTER TABLE sessions RENAME TO broken"); err != nil {
		t.Fatal(err)
	}
	if resp, _ := member.Get("/"); resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("no sessions: status %d", resp.StatusCode)
	}
}
