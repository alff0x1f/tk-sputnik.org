package channels_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

// admin sends actions in the same way as the script of the site.
type admin struct {
	t    *testing.T
	b    apptest.Browser
	user string
}

// do returns the answer without the new line. The fields are pairs of a name and a value.
func (a admin) do(action, topics string, fields ...string) (int, string) {
	a.t.Helper()
	return a.list(action, append([]string{"topics", topics}, fields...))
}

// list sends an action without the IDs of topics.
func (a admin) list(action string, fields []string) (int, string) {
	a.t.Helper()
	form := url.Values{"user": {a.user}, "action": {action}}
	for field := range slices.Chunk(fields, 2) {
		form.Set(field[0], field[1])
	}
	resp, body := a.b.Post("/topics/actions", a.b.URL, form)
	return resp.StatusCode, strings.TrimSpace(body)
}

func (a admin) expect(name, want, action, topics string, fields ...string) {
	a.t.Helper()
	status, body := a.do(action, topics, fields...)
	if status != http.StatusOK || body != want {
		a.t.Errorf("%s: %d %s, want %s", name, status, body, want)
	}
}

// topicStates has all data of the topics, but not the times of the archive and the deletion.
func topicStates(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return value(t, pool, `SELECT string_agg(concat_ws(' ', id, channel_id, pinned, closed, archived_at IS NOT NULL, deleted_at IS NOT NULL, title,
		last_post_id, last_post_at), E'\n' ORDER BY id) FROM topics`)
}

func TestActions(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	// The IDs 1 to 16 have all combinations of the four states. Topic 20 is in a hidden channel.
	for n := range int64(16) {
		addTopic(t, pool, n+1, n%3+1, "Тема "+strconv.FormatInt(n+1, 10), 1)
		exec(t, pool, `UPDATE topics SET pinned = $2 & 1 > 0, closed = $2 & 2 > 0, archived_at = CASE WHEN $2 & 4 > 0 THEN now() END,
			deleted_at = CASE WHEN $2 & 8 > 0 THEN now() END, deleted_by = CASE WHEN $2 & 8 > 0 THEN 1 END WHERE id = $1`, n+1, n)
	}
	addTopic(t, pool, 20, 4, "Скрытая", 1)
	exec(t, pool, "UPDATE users SET role = 'admin' WHERE username = 'member'")
	owner, second := admin{t, p.admin, userID(t, pool, "owner")}, admin{t, p.member, userID(t, pool, "member")}
	all := "16 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 20 99 3"

	before := topicStates(t, pool)
	for _, tt := range []struct{ action, opposite, changed, condition string }{
		{"pin", "unpin", "1,3", "pinned"},
		{"unpin", "pin", "2,4", "NOT pinned"},
		{"close", "open", "1,2", "closed"},
		{"open", "close", "3,4", "NOT closed"},
		{"archive", "unarchive", "1,2,3,4", "archived_at IS NOT NULL"},
		{"unarchive", "archive", "5,6,7,8", "archived_at IS NULL"},
		{"delete", "restore", "1,2,3,4,5,6,7,8", "deleted_at IS NOT NULL AND deleted_by = 1"},
		{"restore", "delete", "9,10,11,12,13,14,15,16", "deleted_at IS NULL AND deleted_by IS NULL"},
	} {
		want := `{"topics":[` + tt.changed + `]}`
		owner.expect(tt.action, want, tt.action, all)
		expect(t, tt.action+": wrong topics", value(t, pool, "SELECT count(*)::text FROM topics WHERE id IN ("+tt.changed+") AND NOT ("+tt.condition+")"), "0")
		owner.expect(tt.action+" again", `{"topics":[]}`, tt.action, all)
		second.expect(tt.opposite+" as the undo", want, tt.opposite, strings.ReplaceAll(tt.changed, ",", " "))
		expect(t, "state after "+tt.action+" and "+tt.opposite, topicStates(t, pool), before)
	}

	// Topics 1, 4 and 7 are in the channel 1 already, and topics from 9 are deleted.
	owner.expect("move", `{"topics":[2,3,5,6,8],"old_channels":[2,3,2,3,2]}`, "move", all, "channel", "1")
	expect(t, "moved topics", value(t, pool, "SELECT string_agg(id::text, ' ' ORDER BY id) FROM topics WHERE channel_id = 1"), "1 2 3 4 5 6 7 8 10 13 16")
	owner.expect("undo of the move", `{"topics":[2,3,5,6,8]}`, "move-back", "2 3 5 6 8", "channel", "1", "old_channels", "2 3 2 3 2")
	expect(t, "state after the undo of the move", topicStates(t, pool), before)

	owner.expect("move", `{"topics":[2,3,5],"old_channels":[2,3,2]}`, "move", "2 3 5", "channel", "1")
	second.expect("second move", `{"topics":[2],"old_channels":[1]}`, "move", "2", "channel", "3")
	owner.expect("delete", `{"topics":[5]}`, "delete", "5")
	owner.expect("late undo", `{"topics":[3]}`, "move-back", "2 3 5", "channel", "1", "old_channels", "2 3 2")
	expect(t, "channels after the late undo", value(t, pool, "SELECT string_agg(channel_id::text, ' ' ORDER BY id) FROM topics WHERE id IN (2, 3, 5)"), "3 3 1")
	owner.expect("no topics", `{"topics":[]}`, "archive", "")
}

var (
	menuActions = regexp.MustCompile(`(?s)<button type="button" data-(?:action|dialog)="([^"]*)"`)
	moveTargets = regexp.MustCompile(`(?s)value="(\d+)" data-name="([^"]*)" data-warning="([^"]*)"( disabled)?>.*?<small>([^<]*?)\s*</small>`)
)

func TestTopicMenu(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	for _, tt := range []struct{ name, set, actions string }{
		{"usual", "closed = false", "pin, close, move-dialog, archive, delete-dialog"},
		{"pinned and closed", "pinned = true, closed = true", "unpin, open, move-dialog, archive, delete-dialog"},
		{"archived", "archived_at = now()", "unarchive, move-dialog, delete-dialog"},
		{"deleted", "deleted_at = now(), deleted_by = 1", "restore"},
	} {
		exec(t, pool, "UPDATE topics SET "+tt.set)
		_, body := p.admin.Get("/topics/1/")
		expect(t, tt.name, texts(menuActions, body), tt.actions)
		if strings.Contains(body, "<dialog") != (tt.name != "deleted") || !strings.Contains(body, `data-address="/topics/actions" data-user="1"`) {
			t.Errorf("%s: wrong windows or notices", tt.name)
		}
		for name, b := range map[string]apptest.Browser{"guest": p.guest, "member": p.member} {
			if _, body := b.Get("/topics/1/"); strings.Contains(body, "topic-actions") || strings.Contains(body, "move-dialog") {
				t.Errorf("%s: a %s has the menu", tt.name, name)
			}
		}
	}

	exec(t, pool, "UPDATE topics SET deleted_at = NULL, deleted_by = NULL")
	exec(t, pool, "INSERT INTO groups (name) VALUES ('Совет')")
	exec(t, pool, "INSERT INTO channels (name, description, position, audience, group_id) VALUES ('Совет', '', 5, 'group', 2), ('Ещё склад', '', 6, 'members', NULL)")
	const (
		all         = "Тему увидят все, включая гостей."
		members     = "Тему увидят все участники."
		instructors = "Тему увидят только участники группы «Инструкторы» и администраторы."
		council     = "Тему увидят только участники группы «Совет» и администраторы."
	)
	for channel, want := range map[int][]string{
		1: {"3 Тайна " + instructors + "  Инструкторы", "2 Склад " + members + "  Только участники", "1 Походы   disabled Все · тема уже здесь",
			"5 Совет " + council + "  Совет", "6 Ещё склад " + members + "  Только участники"},
		2: {"3 Тайна " + instructors + "  Инструкторы", "2 Склад   disabled Только участники · тема уже здесь", "1 Походы " + all + "  Все",
			"5 Совет " + council + "  Совет", "6 Ещё склад   Только участники"},
		3: {"3 Тайна   disabled Инструкторы · тема уже здесь", "2 Склад " + members + "  Только участники", "1 Походы " + all + "  Все",
			"5 Совет " + council + "  Совет", "6 Ещё склад " + members + "  Только участники"},
	} {
		exec(t, pool, "UPDATE topics SET channel_id = $1", channel)
		_, body := p.admin.Get("/topics/1/")
		expect(t, "targets from the channel "+strconv.Itoa(channel), texts(moveTargets, body), strings.Join(want, ", "))
	}
}

func TestActionRejections(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	addTopic(t, pool, 2, 1, "Другая", 1)
	owner, member := userID(t, pool, "owner"), userID(t, pool, "member")
	before := topicStates(t, pool)
	for _, tt := range []struct {
		name   string
		b      apptest.Browser
		user   string
		action string
		fields []string
		status int
		text   string
	}{
		{"guest", p.guest, "0", "archive", nil, 404, ""},
		{"member", p.member, member, "archive", nil, 404, ""},
		{"member with the ID of the owner", p.member, owner, "archive", nil, 404, ""},
		{"insider", p.insider, userID(t, pool, "insider"), "delete", nil, 404, ""},
		{"other account", p.admin, member, "archive", nil, 409, "Вы вошли под другим именем. Обновите страницу."},
		{"no action", p.admin, owner, "", nil, 400, ""},
		{"unknown action", p.admin, owner, "burn", nil, 400, ""},
		{"wrong topics", p.admin, owner, "archive", []string{"topics", "1 x"}, 400, ""},
		{"no target", p.admin, owner, "move", nil, 400, ""},
		{"hidden target", p.admin, owner, "move", []string{"channel", "4"}, 422, "Канал не найден"},
		{"unknown target", p.admin, owner, "move", []string{"channel", "99"}, 422, "Канал не найден"},
		{"undo without the old channels", p.admin, owner, "move-back", []string{"channel", "1", "old_channels", "2"}, 400, ""},
		{"undo to a hidden channel", p.admin, owner, "move-back", []string{"channel", "1", "old_channels", "2 4"}, 422, "Канал не найден"},
	} {
		status, body := admin{t, tt.b, tt.user}.do(tt.action, "1 2", tt.fields...)
		if status != tt.status || !strings.Contains(body, tt.text) {
			t.Errorf("%s: %d %q", tt.name, status, body)
		}
	}
	expect(t, "state", topicStates(t, pool), before)

	// The second topic fails, so the first one must not change too.
	exec(t, pool, "ALTER TABLE topics ADD CHECK (id <> 2 OR archived_at IS NULL)")
	if status, _ := (admin{t, p.admin, owner}).do("archive", "1 2"); status != http.StatusInternalServerError {
		t.Errorf("broken table: status %d", status)
	}
	expect(t, "state after a failure", topicStates(t, pool), before)
}

func TestManyTopics(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	const count = 7500
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) SELECT 1000000 + n, 1 + n % 2, 'Тема' FROM generate_series(1, $1::int) n", count)
	exec(t, pool, "INSERT INTO posts (topic_id, author_id, html, source) SELECT id, 1, 'x', 'x' FROM topics")
	before := topicStates(t, pool)
	var topics []string
	for n := range count {
		topics = append(topics, strconv.Itoa(1000001+n))
	}
	a := admin{t, p.admin, userID(t, pool, "owner")}
	status, body := a.do("move", strings.Join(topics, " "), "channel", "3")
	var changed struct {
		Topics      []int64 `json:"topics"`
		OldChannels []int64 `json:"old_channels"`
	}
	if err := json.Unmarshal([]byte(body), &changed); err != nil || status != http.StatusOK || len(changed.Topics) != count {
		t.Fatalf("move: status %d, %d topics, error %v", status, len(changed.Topics), err)
	}
	join := func(ids []int64) string { return strings.Trim(fmt.Sprint(ids), "[]") }
	if status, _ := a.do("move-back", join(changed.Topics), "channel", "3", "old_channels", join(changed.OldChannels)); status != http.StatusOK {
		t.Errorf("undo: status %d", status)
	}
	if topicStates(t, pool) != before {
		t.Error("the undo did not return all topics")
	}
}
