package events_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

func TestParticipation(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	author := apptest.Register(t, address, "Автор")
	member := apptest.Register(t, address, "Ходок")
	path := create(t, author, "visibility", "members")
	expectPeople := func(name string, want int) {
		t.Helper()
		if n := queryInt(t, pool, "SELECT count(*) FROM event_people"); n != want {
			t.Errorf("%s: %d people, want %d", name, n, want)
		}
	}

	_, body := member.Get(path)
	expectText(t, "before", body, path+"join", "Пойду")
	expectNoText(t, "before", body, path+"leave", path+"edit")
	for range 2 {
		resp, body := member.Post(path+"join", address, nil)
		if resp.StatusCode != http.StatusOK || resp.URL.Path != path {
			t.Errorf("join: status %d at %s", resp.StatusCode, resp.URL)
		}
		expectText(t, "joined", body, "Вы идёте", path+"leave", "<span>Ходок</span>")
		expectPeople("joined", 2)
	}
	for range 2 {
		resp, body := member.Post(path+"leave", address, nil)
		expectStatus(t, "leave", resp, http.StatusOK)
		expectNoText(t, "left", body, "Вы идёте", "<span>Ходок</span>")
		expectPeople("left", 1)
	}
	author.Post(path+"leave", address, nil)
	expectPeople("the author left", 0)

	month := url.Values{"month": {"2027-01"}}
	resp, _ := member.Post(path+"join", address, month)
	if resp.URL.RequestURI() != "/events/?month=2027-01" || !strings.HasPrefix(resp.URL.Fragment, "event-") {
		t.Errorf("join in a month opens %s", resp.URL)
	}

	// The event ends today, so it is still open.
	exec(t, pool, "UPDATE events SET starts_on = $1::date - 1, ends_on = $1::date", inDays(0))
	member.Post(path+"leave", address, nil)
	expectPeople("the last day", 0)
	member.Post(path+"join", address, nil)
	expectPeople("the last day", 1)

	exec(t, pool, "UPDATE events SET ends_on = starts_on")
	_, body = member.Get(path)
	expectText(t, "ended", body, "Участвовали", "<span>Ходок</span>")
	expectNoText(t, "ended", body, "Идут", path+"join", path+"leave", "Вы идёте")
	_, body = apptest.NewBrowser(t, address).Get(path)
	expectNoText(t, "ended for a guest", body, "Войдите, чтобы отметиться")
	for _, action := range []string{"leave", "join"} {
		b := member
		if action == "join" {
			b = author
		}
		resp, _ := b.Post(path+action, address, month)
		if resp.StatusCode != http.StatusOK || resp.URL.Path != path {
			t.Errorf("late %s: status %d at %s", action, resp.StatusCode, resp.URL)
		}
		expectPeople("late "+action, 1)
	}
}

func TestEditAndDelete(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner := apptest.Register(t, address, "owner")
	admin := apptest.Register(t, address, "admin")
	author := apptest.Register(t, address, "author")
	other := apptest.Register(t, address, "other")
	guest := apptest.NewBrowser(t, address)
	exec(t, pool, "UPDATE users SET role = 'admin' WHERE username = 'admin'")

	path := create(t, author)
	for name, b := range map[string]apptest.Browser{"other": other, "guest": guest} {
		resp, _ := b.Get(path + "edit")
		expectStatus(t, name+" opens the form", resp, http.StatusNotFound)
		for _, action := range []string{"edit", "delete"} {
			resp, _ = b.Post(path+action, address, form("title", "Чужое"))
			expectStatus(t, name+" "+action, resp, http.StatusNotFound)
		}
	}
	for _, action := range []string{"join", "leave"} {
		resp, _ := guest.Post(path+action, address, nil)
		expectStatus(t, "guest "+action, resp, http.StatusNotFound)
	}
	if n := queryInt(t, pool, "SELECT count(*) FROM events WHERE title = 'Таганай' AND deleted_at IS NULL"); n != 1 {
		t.Error("a person without the right changed the event")
	}

	for name, b := range map[string]apptest.Browser{"owner": owner, "admin": admin, "author": author} {
		path := create(t, author, "last_day", inDays(1), "start_time", "07:30", "visibility", "members", "description", "План")
		_, body := b.Get(path)
		expectText(t, name, body, path+"edit")
		resp, body := b.Get(path + "edit")
		expectStatus(t, name, resp, http.StatusOK)
		expectText(t, name, body, `value="Таганай"`, `value="`+inDays(1)+`"`, `value="07:30"`, `value="members" checked`,
			">План</textarea>", path+"delete", "<details")

		resp, body = b.Post(path+"edit", address, form("title", "", "place", "Новое место"))
		expectStatus(t, name+": wrong edit", resp, http.StatusUnprocessableEntity)
		expectText(t, name+": wrong edit", body, `id="title-error"`, "Новое место", "«Таганай»")
		resp, body = b.Post(path+"edit", address, form("title", "Зюраткуль", "first_day", inDays(-3)))
		if resp.StatusCode != http.StatusOK || resp.URL.Path != path {
			t.Errorf("%s: edit: status %d at %s", name, resp.StatusCode, resp.URL)
		}
		expectText(t, name+": edit", body, "<h1>Зюраткуль</h1>", "Участвовали", "<dd>author</dd>")
		expectNoText(t, name+": edit", body, "07:30", "План")

		resp, _ = b.Post(path+"delete", address, nil)
		if want := "/events/?month=" + inDays(-3)[:7]; resp.StatusCode != http.StatusOK || resp.URL.RequestURI() != want {
			t.Errorf("%s: delete: status %d at %s, want %s", name, resp.StatusCode, resp.URL, want)
		}
		for who, b := range map[string]apptest.Browser{"owner": owner, "admin": admin, "author": author, "other": other, "guest": guest} {
			for _, page := range []string{path, path + "edit"} {
				resp, _ := b.Get(page)
				expectStatus(t, who+" opens deleted "+page, resp, http.StatusNotFound)
			}
			for _, action := range []string{"join", "leave", "edit", "delete"} {
				resp, _ := b.Post(path+action, address, form())
				expectStatus(t, who+" "+action+" deleted", resp, http.StatusNotFound)
			}
		}
	}
	if n := queryInt(t, pool, `SELECT count(*) FROM events e JOIN event_people p ON p.event_id = e.id
		WHERE deleted_at IS NOT NULL AND title = 'Зюраткуль'`); n != 3 {
		t.Errorf("%d deleted events with their people, want 3", n)
	}
}
