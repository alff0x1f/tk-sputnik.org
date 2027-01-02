package admin_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var deletedRow = regexp.MustCompile(`<a href="/topics/(\d+)/">`)

func TestDeletedTopics(t *testing.T) {
	t.Parallel()
	pool, address := apptest.Start(t)
	owner, member, guest := apptest.Register(t, address, "owner"), apptest.Register(t, address, "member"), apptest.NewBrowser(t, address)
	apptest.Register(t, address, "помощник")
	_, body := owner.Get("/admin/topics/")
	expectText(t, "empty list", body, "Удалённых тем нет.", `<a href="/admin/topics/" aria-current="page">`)

	exec(t, pool, `INSERT INTO channels (name, description, position, audience, hidden_at) VALUES ('Походы', '', 1, 'members', NULL), ('Тайна', '', 2, 'all', now())`)
	exec(t, pool, `INSERT INTO topics (id, channel_id, title, deleted_at, deleted_by)
		SELECT n, 1, 'Тема <' || n || '>', timestamptz '2027-01-01 20:30+00' + n * interval '1 minute', 3 FROM generate_series(1, 26) n`)
	exec(t, pool, `INSERT INTO topics (id, channel_id, title, deleted_at, deleted_by) VALUES (101, 2, 'Скрытая', now(), 1), (102, 1, 'Живая', NULL, NULL)`)
	for name, b := range map[string]apptest.Browser{"guest": guest, "member": member} {
		if resp, body := b.Get("/admin/topics/"); resp.StatusCode != http.StatusNotFound || strings.Contains(body, "Тема") {
			t.Errorf("%s: status %d", name, resp.StatusCode)
		}
	}
	_, body = owner.Get("/admin/topics/")
	if rows := deletedRow.FindAllStringSubmatch(body, -1); len(rows) != 25 || rows[0][1] != "26" || rows[24][1] != "2" {
		t.Errorf("wrong first page: %v", rows)
	}
	expectText(t, "first page", body, "Тема &lt;26&gt;", "Походы · Удалено 2 янв 2027, 01:56 · помощник", "1 из 2",
		`<li data-topics="26">`, `data-action="restore" aria-label="Восстановить: Тема &lt;26&gt;"`, `data-address="/topics/actions" data-user="1"`)
	expectNoText(t, "first page", body, "Скрытая", "Живая")
	_, body = owner.Get("/admin/topics/?page=2")
	if rows := deletedRow.FindAllStringSubmatch(body, -1); len(rows) != 1 || rows[0][1] != "1" {
		t.Errorf("wrong second page: %v", rows)
	}
	resp, _ := owner.Get("/admin/topics/?page=3")
	expectPage(t, "page after the last one", resp, "/admin/topics/?page=2")
	if resp, _ := owner.Get("/admin/topics/?page=x"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("wrong page: status %d", resp.StatusCode)
	}

	exec(t, pool, "UPDATE users SET id = 500 WHERE id = 3")
	_, body = owner.Get("/admin/topics/")
	expectText(t, "after the change of the ID", body, "помощник")
	if _, err := pool.Exec(t.Context(), "UPDATE topics SET deleted_by = NULL WHERE id = 1"); err == nil {
		t.Error("the database accepted a deletion without a person")
	}
}
