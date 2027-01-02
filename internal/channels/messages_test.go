package channels_test

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	messageID = regexp.MustCompile(`<article id="post-(\d+)"`)
	replyTo   = regexp.MustCompile(`<a class="reply-to" href="#post-(\d+)">([^<]*)</a>`)
)

// userID returns the ID of a user as the page has it.
func userID(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	return value(t, pool, "SELECT id::text FROM users WHERE username = $1", name)
}

func value(t *testing.T, pool *pgxpool.Pool, query string, args ...any) string {
	t.Helper()
	var result string
	if err := pool.QueryRow(t.Context(), query, args...).Scan(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

// fields returns a form with the changes, which are pairs of a name and a value.
func fields(base map[string]string, changes ...string) map[string]string {
	result := maps.Clone(base)
	for change := range slices.Chunk(changes, 2) {
		result[change[0]] = change[1]
	}
	return result
}

func TestCommentPages(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 100, 1, "Длинная", 42)
	addTopic(t, pool, 200, 1, "Вопрос", 1)
	form := map[string]string{"user": userID(t, pool, "insider")}
	sent := 0
	send := func(topic string, changes ...string) string {
		t.Helper()
		sent++
		resp, body := p.insider.Send("/topics/"+topic+"/comments", fields(form, append(changes, "key", fmt.Sprintf("key-%08d", sent))...))
		expectStatus(t, "send", resp, http.StatusCreated)
		id := texts(messageID, body)
		want := "#post-" + id
		if !strings.HasSuffix(resp.Header.Get("Location"), want) {
			t.Errorf("location %q, want the end %q", resp.Header.Get("Location"), want)
		}
		return id
	}

	first := send("100", "text", "Ответ", "parent", "1001")
	second := send("100", "text", "Ещё", "parent", "1001", "reply_to", first)
	comment := send("100", "text", " Строка & <b>\r\nдругая :smile: \n")
	_, body := p.guest.Get("/topics/100/")
	ids := strings.Split(texts(messageID, body), ", ")
	if got := strings.Join(ids[:4], " "); got != "1001 "+first+" "+second+" 1002" || len(ids) != 22 {
		t.Errorf("first page: %d comments, the first are %s", len(ids), got)
	}
	expect(t, "answered reply", texts(replyTo, body), first+" insider")
	if !strings.Contains(body, ">insider</a>, <p>Ещё</p>") {
		t.Error("no comma after the name")
	}
	for text, want := range map[string]int{"44 комментария": 1, `class="replies"`: 1, `data-parent="1001"`: 1, `id="replies-1001"`: 1, `class="respond">`: 22,
		`href="/topics/100/?page=3#post-` + comment + `"`: 1, `data-user="0"`: 1} {
		if got := strings.Count(body, text); got != want {
			t.Errorf("%q: %d times, want %d", text, got, want)
		}
	}
	_, body = p.guest.Get("/topics/100/?page=3")
	expect(t, "last page", texts(messageID, body), "1041, "+comment)
	if !strings.Contains(body, "Строка &amp; &lt;b&gt;<br>другая <img") {
		t.Error("wrong text of the comment")
	}
	for id, want := range map[string]string{second: "/topics/100/#post-" + second, comment: "/topics/100/?page=3#post-" + comment,
		"1000": "/topics/100/#post-1000", "1021": "/topics/100/?page=2#post-1021", "1040": "/topics/100/?page=2#post-1040"} {
		resp, _ := p.guest.Get("/posts/" + id + "/")
		expect(t, "post "+id, strings.TrimPrefix(resp.URL.String(), p.guest.URL), want)
	}
	expect(t, "source", value(t, pool, "SELECT source FROM posts WHERE id = "+comment), "Строка & <b>\nдругая :smile:")

	_, body = p.guest.Get("/topics/?filter=unanswered")
	expect(t, "without replies", texts(topicName, body), "Вопрос")
	answer := send("200", "text", "Первый")
	_, body = p.guest.Get("/topics/")
	expect(t, "order", texts(topicName, body), "Вопрос, Длинная")
	expect(t, "counts", texts(tabCount, body), "Все темы 2, Без ответов 0")
	send("100", "text", "Наверх", "parent", "1002")
	_, body = p.guest.Get("/channels/1/")
	expect(t, "order after a reply", texts(topicName, body), "Длинная, Вопрос")
	if !strings.Contains(body, "<p>Наверх</p>") || !regexp.MustCompile(`45\s*<span class="sr-only">комментариев`).MatchString(body) {
		t.Error("the list does not show the reply")
	}
	_, body = p.guest.Get("/topics/200/")
	expect(t, "short topic", texts(messageID, body), answer)
}

func TestCommentRejections(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	for id := range int64(4) {
		addTopic(t, pool, id+1, id+1, "Тема", 3)
	}
	addTopic(t, pool, 5, 1, "Закрытая", 2)
	exec(t, pool, "UPDATE topics SET closed = true WHERE id = 5")
	exec(t, pool, `INSERT INTO posts (id, topic_id, author_id, html, source, parent_id) SELECT n, 1, 1, '', '', p
		FROM (VALUES (100, 11), (101, 12)) v (n, p)`)
	member := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "text": "Текст"}
	admin := fields(member, "user", userID(t, pool, "owner"))
	long := strings.Repeat("😀", 5000)
	for _, tt := range []struct {
		name   string
		b      apptest.Browser
		topic  string
		form   map[string]string
		status int
		text   string
	}{
		{"guest", p.guest, "1", member, 404, ""},
		{"closed channel", p.member, "3", member, 404, ""},
		{"hidden channel", p.admin, "4", admin, 404, ""},
		{"no topic", p.member, "99", member, 404, ""},
		{"wrong topic", p.member, "x", member, 404, ""},
		{"closed topic", p.member, "5", member, 409, "Тема закрыта"},
		{"reply in a closed topic", p.member, "5", fields(member, "parent", "51"), 409, "Тема закрыта"},
		{"other account", p.member, "1", admin, 409, "под другим именем"},
		{"no key", p.member, "1", fields(member, "key", ""), 400, ""},
		{"no text", p.member, "1", fields(member, "text", " \n\u200b"), 422, "Напишите текст"},
		{"long text", p.member, "1", fields(member, "text", long+"ab"), 422, "Лишних знаков: 2."},
		{"huge text", p.member, "1", fields(member, "text", strings.Repeat("a", 2<<20)), 413, "слишком большое"},
		{"leader as the parent", p.member, "1", fields(member, "parent", "10"), 422, "не найден"},
		{"third level", p.member, "1", fields(member, "parent", "100"), 422, "не найден"},
		{"parent from a different topic", p.member, "1", fields(member, "parent", "21"), 422, "не найден"},
		{"wrong parent", p.member, "1", fields(member, "parent", "x"), 422, "не найден"},
		{"reply from a different group", p.member, "1", fields(member, "parent", "11", "reply_to", "101"), 422, "не найден"},
		{"answer to the first-level comment", p.member, "1", fields(member, "parent", "11", "reply_to", "11"), 422, "не найден"},
		{"reply without a parent", p.member, "1", fields(member, "reply_to", "100"), 422, "не найден"},
	} {
		resp, body := tt.b.Send("/topics/"+tt.topic+"/comments", tt.form)
		expectStatus(t, tt.name, resp, tt.status)
		if !strings.Contains(body, tt.text) {
			t.Errorf("%s: %q does not contain %q", tt.name, body, tt.text)
		}
	}
	expect(t, "saved posts", value(t, pool, "SELECT count(*)::text FROM posts"), "16")
	resp, _ := p.member.Send("/topics/1/comments", fields(member, "text", long, "parent", "11", "reply_to", "100"))
	expectStatus(t, "longest text", resp, http.StatusCreated)

	_, body := p.member.Get("/topics/5/")
	if strings.Contains(body, "Ответить") || strings.Contains(body, "comment-field") {
		t.Error("a closed topic has a field for comments")
	}
	for name, query := range map[string]string{
		"parent from a different topic":   "UPDATE posts SET parent_id = 11 WHERE id = 22",
		"answered from a different topic": "UPDATE posts SET reply_to_id = 20 WHERE id = 100",
		"answered reply without a parent": "UPDATE posts SET reply_to_id = 11 WHERE id = 12",
	} {
		if _, err := pool.Exec(t.Context(), query); err == nil {
			t.Errorf("the database accepted: %s", name)
		}
	}
}

func TestRepeatedComment(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	addTopic(t, pool, 1, 1, "Тема", 1)
	addTopic(t, pool, 2, 1, "Другая", 1)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "text": "Один раз"}
	var requests sync.WaitGroup
	answers := make([]string, 8)
	for i := range answers {
		requests.Go(func() {
			resp, body := p.member.Send("/topics/1/comments", form)
			answers[i] = strconv.Itoa(resp.StatusCode) + resp.Header.Get("Location") + body
		})
	}
	requests.Wait()
	for _, answer := range answers {
		if !strings.HasPrefix(answer, "201/topics/1/#post-") || answer != answers[0] {
			t.Errorf("answer %q, want %q", answer, answers[0])
		}
	}
	exec(t, pool, "UPDATE topics SET closed = true WHERE id = 1")
	resp, _ := p.member.Send("/topics/1/comments", form)
	expectStatus(t, "repeated after the topic closed", resp, http.StatusCreated)
	resp, _ = p.member.Send("/topics/2/comments", form)
	expectStatus(t, "same key in a different topic", resp, http.StatusUnprocessableEntity)
	expect(t, "comments", value(t, pool, "SELECT count(*)::text FROM posts WHERE source = 'Один раз'"), "1")

	resp, _ = p.insider.Send("/topics/2/comments", fields(form, "user", userID(t, pool, "insider")))
	expectStatus(t, "same key of a different author", resp, http.StatusCreated)
}
