package channels_test

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	newList    = regexp.MustCompile(`data-messages="([^"]*)"`)
	newArticle = regexp.MustCompile(`<article id="post-(\d+)" class="is-new">`)
)

func TestNewMessages(t *testing.T) {
	t.Parallel()
	pool, address, p := start(t)
	addTopic(t, pool, 100, 1, "Тема", 25)
	member, insider := userID(t, pool, "member"), userID(t, pool, "insider")
	sent := 0
	send := func(b apptest.Browser, user string, changes ...string) string {
		t.Helper()
		sent++
		form := fields(map[string]string{"user": user, "key": fmt.Sprintf("key-%08d", sent), "text": "Текст"}, changes...)
		resp, body := b.Send("/topics/100/comments", form)
		expectStatus(t, "send", resp, http.StatusCreated)
		return texts(messageID, body)
	}
	expectNew := func(name string, b apptest.Browser, page, list, marked string) {
		t.Helper()
		_, body := b.Get("/topics/100/" + page)
		expect(t, name+" list", texts(newList, body), list)
		expect(t, name+" marks", texts(newArticle, body), marked)
	}
	see := func(b apptest.Browser, user, ids string) int {
		t.Helper()
		resp, _ := b.Post("/topics/100/seen", address, url.Values{"user": {user}, "ids": {ids}})
		return resp.StatusCode
	}

	before := send(p.insider, insider)
	expectNew("first visit", p.member, "", "", "")
	own := send(p.member, member)
	comment := send(p.insider, insider)
	reply := send(p.insider, insider, "parent", "1001")
	answer := send(p.insider, insider, "parent", "1001", "reply_to", reply)
	exec(t, pool, "INSERT INTO posts (id, topic_id, author_id, html, phpbb_id) VALUES (200000, 100, 1, 'Из архива', 200000)")
	list := fmt.Sprintf("%s:1001:1 %s:1001:1 %s:%s:2", reply, answer, comment, comment)
	expectNew("first page", p.member, "", list, reply+", "+answer)
	expectNew("second page", p.member, "?page=2", list, comment)
	expectNew("first visit of a different member", p.admin, "", "", "")
	expectNew("guest", p.guest, "", "", "")
	_, body := p.guest.Get("/topics/100/")
	if strings.Contains(body, "new-messages") {
		t.Error("a guest has the button")
	}

	expect(t, "statuses", fmt.Sprint(
		see(p.guest, member, reply), see(p.member, insider, reply), see(p.member, member, "x"), see(p.member, member, reply+" "+before+" "+own+" 1002 999999"),
		see(p.member, member, reply)), "404 400 400 204 204")
	expect(t, "reads", value(t, pool, "SELECT string_agg(post_id::text, ' ') FROM post_reads"), reply)
	expectNew("after the reply", p.member, "", fmt.Sprintf("%s:1001:1 %s:%s:2", answer, comment, comment), answer)

	// The marks follow the member when an import changes the ID.
	exec(t, pool, "UPDATE users SET id = 5000 WHERE username = 'member'")
	expectNew("after the change of the ID", p.member, "", fmt.Sprintf("%s:1001:1 %s:%s:2", answer, comment, comment), answer)

	exec(t, pool, "UPDATE topics SET closed = true WHERE id = 100")
	expectNew("closed topic", p.member, "", fmt.Sprintf("%s:1001:1 %s:%s:2", answer, comment, comment), answer)
	exec(t, pool, "UPDATE channels SET hidden_at = now() WHERE id = 1")
	expect(t, "hidden channel", fmt.Sprint(see(p.member, "5000", answer)), "404")
}

func TestNewMessagesInOwnTopic(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	resp, _ := p.member.Send("/topics/new", map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "channel": "1", "title": "Тема", "text": "Текст"})
	expectStatus(t, "topic", resp, http.StatusCreated)
	topic := resp.Header.Get("Location")
	resp, body := p.insider.Send(topic+"comments", map[string]string{"user": userID(t, pool, "insider"), "key": "key-00000000", "text": "Ответ"})
	expectStatus(t, "comment", resp, http.StatusCreated)
	id := texts(messageID, body)
	// The author did not open the topic after they wrote it.
	_, body = p.member.Get(topic)
	expect(t, "new messages", texts(newList, body), id+":"+id+":1")
}
