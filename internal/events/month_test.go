package events_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

// insert adds an event of the first user and returns its ID. The start time can be empty.
func insert(t *testing.T, pool *pgxpool.Pool, title, first, last, start string) string {
	t.Helper()
	return strconv.Itoa(queryInt(t, pool, `INSERT INTO events (author_id, type, title, place, description, starts_on, ends_on, start_time, members_only)
		SELECT min(id), 'hike', $1, 'Вокзал', '', $2::text::date, $3::text::date, nullif($4::text, '')::time, false FROM users RETURNING id`, title, first, last, start))
}

func expectOrder(t *testing.T, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		_, rest, found := strings.Cut(body, text)
		if !found {
			t.Errorf("no %q in its place", text)
			return
		}
		body = rest
	}
}

func TestMonthPage(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	member := apptest.Register(t, address, "member")
	guest := apptest.NewBrowser(t, address)

	resp, body := guest.Get("/events/?month=2086-06")
	expectStatus(t, "empty month", resp, http.StatusOK)
	expectText(t, "empty month", body, "Июнь 2086", "В этом месяце событий нет.", "?month=2086-05", "?month=2086-07",
		`href="/events/" aria-current="page"`)
	for _, month := range []string{"2086-13", "2086-6", "x", "10000-01"} {
		resp, _ = guest.Get("/events/?month=" + month)
		expectStatus(t, month, resp, http.StatusNotFound)
	}
	_, body = guest.Get("/events/")
	expectText(t, "current month", body, clubtime.FormatMonth(clubtime.Today()), `aria-current="date"`)

	// The first day of June 2086 is a Saturday, so the grid starts on 27 May.
	late := insert(t, pool, "Поздно", "2086-06-15", "2086-06-15", "19:00")
	early := insert(t, pool, "Рано", "2086-06-15", "2086-06-15", "07:00")
	noTime := insert(t, pool, "Без времени", "2086-06-15", "2086-06-15", "")
	long := insert(t, pool, "Долго", "2086-06-15", "2086-06-16", "23:00")
	started := insert(t, pool, "С мая", "2086-05-20", "2086-06-02", "")
	var may []string
	for range 5 {
		may = append(may, insert(t, pool, "Только май", "2086-05-28", "2086-05-28", ""))
	}
	secret := insert(t, pool, "Тайна", "2086-06-15", "2086-06-15", "20:00")
	deleted := insert(t, pool, "Удалено", "2086-06-15", "2086-06-15", "")
	exec(t, pool, "UPDATE events SET members_only = true WHERE title = 'Тайна'")
	exec(t, pool, "UPDATE events SET deleted_at = now() WHERE title = 'Удалено'")

	_, body = guest.Get("/events/?month=2086-06")
	_, list, _ := strings.Cut(body, "month-list")
	expectOrder(t, list, `id="event-`+started, "20 мая – 2 июня 2086", `id="event-`+long, `id="event-`+noTime, `id="event-`+early, `id="event-`+late)
	expectText(t, "guest", body, `href="/events/?month=2086-06#event-`+late+`" aria-label="Ещё 1, 15 июня"`,
		`href="/events/?month=2086-05#event-`+may[2]+`" aria-label="Ещё 3, 28 мая"`,
		`href="/events/?month=2086-06#event-`+long+`" aria-label="События, 15 июня"`, "Идут:")
	expectNoText(t, "guest", body, "Тайна", "Удалено", "event-"+secret, "event-"+deleted, "/events/new", "Добавить", "Пойду")
	expectNoText(t, "list of June", list, "Только май")

	_, body = member.Get("/events/?month=2086-06")
	expectText(t, "member", body, `aria-label="Ещё 2, 15 июня"`, "Тайна", `href="/events/new?date=2086-06-20"`, `href="/events/new"`)
	expectNoText(t, "member", body, "Удалено")
	_, form := member.Get("/events/new?date=2086-06-20")
	expectText(t, "form from a free day", form, `value="2086-06-20"`)

	inMonth := map[string][]string{"month": {"2086-06"}}
	resp, body = member.Post("/events/"+late+"/join", address, inMonth)
	if resp.URL.RequestURI() != "/events/?month=2086-06" || resp.URL.Fragment != "event-"+late {
		t.Errorf("join opens %s", resp.URL)
	}
	expectText(t, "joined", body, "Вы идёте", "/events/"+late+"/leave", "/events/"+early+"/join")
	_, body = member.Post("/events/"+late+"/leave", address, inMonth)
	expectNoText(t, "left", body, "Вы идёте")

	exec(t, pool, "ALTER TABLE events RENAME TO broken")
	resp, _ = guest.Get("/events/")
	expectStatus(t, "database failure", resp, http.StatusInternalServerError)
}

func TestMonthPageToday(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	member := apptest.Register(t, address, "member")
	month := "/events/?month=" + inDays(-1)[:7]
	past := insert(t, pool, "Вчера", inDays(-1), inDays(-1), "")
	now := insert(t, pool, "Сейчас", inDays(-1), inDays(0), "")

	_, body := member.Get(month)
	expectText(t, "month of yesterday", body, "bar-ended", "Участвовали:", "/events/"+now+"/join")
	expectNoText(t, "month of yesterday", body, "/events/"+past+"/join", "date="+inDays(-1))
	_, body = member.Get("/events/")
	expectText(t, "current month", body, "/events/new?date="+inDays(0))
	expectNoText(t, "current month", body, "/events/new?date="+inDays(-1))
}
