package markdown_test

import (
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
)

func TestComment(t *testing.T) {
	t.Parallel()
	link := func(address string) string { return `<a href="` + address + `" rel="nofollow ugc">` + address + "</a>" }
	smile := `<img src="/static/img/smilies/smile.gif" alt=":smile:" width="20" height="24">`
	for _, tt := range []struct{ name, text, want string }{
		{"text", "Идём\nв *горы*", "Идём<br>в *горы*"},
		{"HTML", `<b onclick="x">&amp;</b>`, "&lt;b onclick=&#34;x&#34;&gt;&amp;amp;&lt;/b&gt;"},
		{"link", "Карта: https://example.org/a?b=1&c=2.", "Карта: " + link("https://example.org/a?b=1&amp;c=2") + "."},
		{"link in brackets", "(см. https://ru.wikipedia.org/wiki/Уфа_(река))!", "(см. " + link("https://ru.wikipedia.org/wiki/Уфа_(река)") + ")!"},
		{"two links", "HTTP://a.b, http://c.d", link("HTTP://a.b") + ", " + link("http://c.d")},
		{"link with a quote", `https://a.b/"onclick="x`, link("https://a.b/") + "&#34;onclick=&#34;x"},
		{"no links", "javascript:alert(1) ftp://a.b https:// http://:80 www.a.b", "javascript:alert(1) ftp://a.b https:// http://:80 www.a.b"},
		{"smileys", ":smile::smile: a:smile:", smile + smile + " a" + smile},
		{"unknown smiley", "12:nothing:smile: :) :SMILE:", "12:nothing" + smile + " :) :SMILE:"},
		{"smiley in an address", "https://a.b/:smile:x", link("https://a.b/:smile:x")},
	} {
		if got := markdown.Comment(tt.text); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", tt.name, got, tt.want)
		}
	}
}
