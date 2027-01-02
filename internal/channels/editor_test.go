package channels_test

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
)

var (
	offeredChannel = regexp.MustCompile(`<button type="button" value="\d+"><span class="channel-picked">.*?<strong>([^<]*)</strong>`)
	picked         = regexp.MustCompile(`data-selected="(\d+)"`)
	newTopicLink   = regexp.MustCompile(`href="(/topics/new[^"]*)" data-login`)
)

func TestEditorPage(t *testing.T) {
	t.Parallel()
	_, _, p := start(t)
	for _, tt := range []struct {
		name, address string
		b             apptest.Browser
		status        int
		channels      string
		picked        string
	}{
		{"guest", "/topics/new", p.guest, 200, "", ""},
		{"guest from a channel", "/topics/new?channel=1", p.guest, 200, "", ""},
		{"guest from a closed channel", "/topics/new?channel=2", p.guest, 404, "", ""},
		{"member", "/topics/new", p.member, 200, "Склад, Походы", "0"},
		{"member from a channel", "/topics/new?channel=2", p.member, 200, "Склад, Походы", "2"},
		{"member from a closed channel", "/topics/new?channel=3", p.member, 404, "", ""},
		{"insider", "/topics/new?channel=3", p.insider, 200, "Тайна, Склад, Походы", "3"},
		{"admin from a hidden channel", "/topics/new?channel=4", p.admin, 404, "", ""},
		{"wrong channel", "/topics/new?channel=x", p.member, 404, "", ""},
	} {
		resp, body := tt.b.Get(tt.address)
		expectStatus(t, tt.name, resp, tt.status)
		expect(t, tt.name+" channels", texts(offeredChannel, body), tt.channels)
		expect(t, tt.name+" picked", texts(picked, body), tt.picked)
	}
	for address, want := range map[string]string{"/channels/1/": "/topics/new?channel=1", "/topics/": "/topics/new", "/topics/new?channel=1": "/topics/new?channel=1"} {
		_, body := p.guest.Get(address)
		expect(t, "button on "+address, texts(newTopicLink, body), want)
	}
}

func TestNewTopic(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	form := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "channel": "2", "title": " Новая \n тема ",
		"text": "Текст **жирный**\r\n<b>не HTML</b>\n\n![](https://pic.example/a.png)"}
	var requests sync.WaitGroup
	answers := make([]string, 8)
	for i := range answers {
		requests.Go(func() {
			resp, _ := p.member.Send("/topics/new", form)
			answers[i] = strconv.Itoa(resp.StatusCode) + resp.Header.Get("Location")
		})
	}
	requests.Wait()
	id := value(t, pool, "SELECT id::text FROM topics")
	for _, answer := range answers {
		expect(t, "answer", answer, "201/topics/"+id+"/")
	}
	_, body := p.member.Get("/topics/" + id + "/")
	for _, want := range []string{"<h1>Новая тема</h1>", "Текст <strong>жирный</strong><br>&lt;b&gt;не HTML&lt;/b&gt;", `<a href="https://pic.example/a.png"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the topic does not have %q", want)
		}
	}
	expect(t, "source", value(t, pool, "SELECT source FROM posts"), strings.ReplaceAll(form["text"], "\r", ""))
	expect(t, "excerpt", value(t, pool, "SELECT excerpt FROM posts"), "Текст жирный <b>не HTML</b> https://pic.example/a.png")
	_, body = p.member.Get("/channels/2/")
	if !strings.Contains(body, "/\">Новая тема</a>") {
		t.Error("the channel does not show the topic")
	}
	resp, _ := p.guest.Get("/topics/" + id + "/")
	expectStatus(t, "guest", resp, http.StatusNotFound)

	longest := fields(form, "key", "key-00000001", "title", strings.Repeat("😀", 120), "text", strings.Repeat("ж", 50000))
	resp, _ = p.member.Send("/topics/new", longest)
	expectStatus(t, "longest topic", resp, http.StatusCreated)
}

func TestTopicRejections(t *testing.T) {
	t.Parallel()
	pool, _, p := start(t)
	member := map[string]string{"user": userID(t, pool, "member"), "key": "key-00000000", "channel": "1", "title": "Тема", "text": "Текст"}
	admin := fields(member, "user", userID(t, pool, "owner"))
	for _, tt := range []struct {
		name   string
		b      apptest.Browser
		form   map[string]string
		status int
		text   string
	}{
		{"guest", p.guest, member, 404, ""},
		{"closed channel", p.member, fields(member, "channel", "3"), 404, ""},
		{"hidden channel", p.admin, fields(admin, "channel", "4"), 404, ""},
		{"no channel", p.member, fields(member, "channel", ""), 422, "Выберите канал"},
		{"other account", p.member, admin, 409, "под другим именем"},
		{"no key", p.member, fields(member, "key", "x"), 400, ""},
		{"no title", p.member, fields(member, "title", " \u200b "), 422, "Напишите заголовок"},
		{"long title", p.member, fields(member, "title", strings.Repeat("я", 123)), 422, "Лишних знаков: 3."},
		{"no text", p.member, fields(member, "text", "&nbsp;\n\n>"), 422, "Напишите текст"},
		{"long text", p.member, fields(member, "text", strings.Repeat("я", 50001)), 422, "Лишних знаков: 1."},
		{"photo without a file", p.member, fields(member, "text", "![](photo:"+strings.Repeat("a", 32)+")"), 422, "фото"},
		{"huge text", p.member, fields(member, "text", strings.Repeat("a", 2<<20)), 413, "слишком большое"},
	} {
		resp, body := tt.b.Send("/topics/new", tt.form)
		expectStatus(t, tt.name, resp, tt.status)
		if !strings.Contains(body, tt.text) {
			t.Errorf("%s: %q does not contain %q", tt.name, body, tt.text)
		}
	}
	expect(t, "saved topics", value(t, pool, "SELECT count(*)::text FROM topics"), "0")
}

func TestPreview(t *testing.T) {
	t.Parallel()
	_, _, p := start(t)
	form := map[string]string{"text": "**a**\r\n<i>"}
	resp, body := p.member.Send("/topics/new/preview", form)
	expectStatus(t, "member", resp, http.StatusOK)
	expect(t, "HTML", body, "<p><strong>a</strong><br>&lt;i&gt;</p>")
	resp, _ = p.guest.Send("/topics/new/preview", form)
	expectStatus(t, "guest", resp, http.StatusNotFound)
}
