package events_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

// inDays returns a date relative to today. The tests must not run across midnight in Ufa.
func inDays(days int) string {
	return clubtime.Today().AddDate(0, 0, days).Format(time.DateOnly)
}

func form(changes ...string) url.Values {
	v := url.Values{"type": {"hike"}, "title": {"Таганай"}, "place": {"Вокзал"}, "first_day": {inDays(0)}, "visibility": {"all"}}
	for change := range slices.Chunk(changes, 2) {
		v.Set(change[0], change[1])
	}
	return v
}

// create returns the address of the new event.
func create(t *testing.T, b apptest.Browser, changes ...string) string {
	t.Helper()
	resp, body := b.Post("/events/new", b.URL, form(changes...))
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(resp.URL.Path, "/events/") || resp.URL.Path == "/events/new" {
		t.Fatalf("create: status %d at %s, body %q", resp.StatusCode, resp.URL, body)
	}
	return resp.URL.Path
}

func exec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func queryInt(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var value int
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func expectStatus(t *testing.T, name string, resp apptest.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Errorf("%s: status %d, want %d", name, resp.StatusCode, want)
	}
}

func expectText(t *testing.T, name, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !strings.Contains(body, text) {
			t.Errorf("%s: no %q", name, text)
		}
	}
}

func expectNoText(t *testing.T, name, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(body, text) {
			t.Errorf("%s: there is %q", name, text)
		}
	}
}

func TestCreate(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	author := apptest.Register(t, address, "Автор")
	path := create(t, author, "title", " Поход <b> ", "last_day", inDays(2), "start_time", "07:30",
		"description", "Первая\r\nВторая", "type", "lecture")
	_, body := author.Get(path)
	expectText(t, "event page", body, "<h1>Поход &lt;b&gt;</h1>", "07:30", "Вокзал", "Первая\nВторая", "Лекция",
		"<dd>Автор</dd>", `<span class="count">1</span>`, "<span>Автор</span>")
	if n := queryInt(t, pool, "SELECT count(*) FROM events WHERE NOT members_only AND ends_on = starts_on + 2"); n != 1 {
		t.Errorf("%d correct events", n)
	}

	_, body = author.Post("/events/new", address, form("title", "a\x00b\xff"))
	expectText(t, "wrong bytes", body, "<h1>a\uFFFDb\uFFFD</h1>")
}

func TestCreateWithErrors(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	member := apptest.Register(t, address, "member")
	typed := form("title", strings.Repeat("я", 81), "place", "Дом & сад", "description", "Строка\nещё",
		"first_day", inDays(-1), "last_day", inDays(-2), "start_time", "07:15", "type", "competition", "visibility", "members")
	resp, body := member.Post("/events/new", address, typed)
	expectStatus(t, "wrong form", resp, http.StatusUnprocessableEntity)
	expectText(t, "wrong form", body, `id="title-error"`, `id="first_day-error"`, `id="last_day-error"`,
		strings.Repeat("я", 81), "Дом &amp; сад", ">Строка\nещё</textarea>", `value="`+inDays(-1)+`"`, `value="`+inDays(-2)+`"`,
		`value="07:15"`, `value="competition" checked`, `value="members" checked`)
	expectNoText(t, "wrong form", body, `id="place-error"`)

	resp, body = member.Post("/events/new", address, form("last_day", inDays(60)))
	expectStatus(t, "61 days", resp, http.StatusUnprocessableEntity)
	expectText(t, "61 days", body, "Событие не может длиться больше 60 дней")
	resp, _ = member.Post("/events/new", address, form("description", strings.Repeat("😀", 1001)))
	expectStatus(t, "long description", resp, http.StatusUnprocessableEntity)

	if n := queryInt(t, pool, "SELECT count(*) FROM events"); n != 0 {
		t.Errorf("%d events after errors", n)
	}
	create(t, member, "last_day", inDays(59), "description", strings.Repeat("😀", 1000))
}

func TestNewForm(t *testing.T) {
	t.Parallel()
	_, address := apptest.Start(t)
	member := apptest.Register(t, address, "member")
	for date, want := range map[string]string{
		inDays(5): inDays(5), inDays(0): inDays(0), inDays(-1): inDays(0), "": inDays(0), "x": inDays(0),
	} {
		resp, body := member.Get("/events/new?date=" + date)
		expectStatus(t, date, resp, http.StatusOK)
		expectText(t, date, body, `value="`+want+`" min="`+inDays(0)+`"`)
	}
}

func TestGuest(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	author := apptest.Register(t, address, "Организатор")
	walker := apptest.Register(t, address, "Ходок")
	guest := apptest.NewBrowser(t, address)
	open := create(t, author)
	closed := create(t, author, "visibility", "members")
	exec(t, pool, "INSERT INTO event_people (event_id, user_id) SELECT e.id, u.id FROM events e, users u WHERE username = 'Ходок'")

	resp, body := guest.Get(open)
	expectStatus(t, "open event", resp, http.StatusOK)
	expectText(t, "open event", body, "Организатор", `<span class="count">2</span>`, "Войдите, чтобы отметиться")
	expectNoText(t, "open event", body, "Ходок", "event-people")
	for _, path := range []string{open, closed} {
		_, body = walker.Get(path)
		expectText(t, "member at "+path, body, "Ходок")
	}

	_, unknown := guest.Get("/unknown")
	for _, path := range []string{closed, "/events/999/", "/events/x/", "/events/99999999999999999999/"} {
		resp, body = guest.Get(path)
		expectStatus(t, path, resp, http.StatusNotFound)
		if body != unknown {
			t.Errorf("%s: body %q", path, body)
		}
	}

	exec(t, pool, "UPDATE events SET members_only = NOT members_only")
	resp, _ = guest.Get(open)
	expectStatus(t, "closed after a change", resp, http.StatusNotFound)
	resp, _ = guest.Get(closed)
	expectStatus(t, "opened after a change", resp, http.StatusOK)

	resp, body = guest.Get("/events/new?date=" + inDays(3))
	expectStatus(t, "new event", resp, http.StatusOK)
	expectText(t, "new event", body, "Войдите или зарегистрируйтесь")
	expectNoText(t, "new event", body, "event-form")
	for _, path := range []string{"/events/", "/events/new", open, "/events/unknown"} {
		for _, origin := range []string{address, "https://evil.example"} {
			resp, _ = guest.Post(path, origin, form())
			expectStatus(t, "guest POST "+path, resp, http.StatusNotFound)
		}
	}
	resp, _ = author.Post("/events/new", "https://evil.example", form())
	expectStatus(t, "post from another site", resp, http.StatusForbidden)
	if n := queryInt(t, pool, "SELECT count(*) FROM events"); n != 2 {
		t.Errorf("%d events, want 2", n)
	}
}

func TestDatabaseFailure(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	member := apptest.Register(t, address, "member")
	path := create(t, member)
	exec(t, pool, "ALTER TABLE sessions RENAME TO broken")
	for _, p := range []string{"/events/new", path} {
		resp, _ := member.Get(p)
		expectStatus(t, "no sessions: "+p, resp, http.StatusInternalServerError)
	}
	exec(t, pool, "ALTER TABLE broken RENAME TO sessions")
	exec(t, pool, "ALTER TABLE event_people RENAME TO broken")
	resp, _ := member.Get(path)
	expectStatus(t, "no people", resp, http.StatusInternalServerError)
	resp, _ = member.Post("/events/new", address, form())
	expectStatus(t, "create", resp, http.StatusInternalServerError)
	if n := queryInt(t, pool, "SELECT count(*) FROM events"); n != 1 {
		t.Errorf("%d events, want 1", n)
	}
}
