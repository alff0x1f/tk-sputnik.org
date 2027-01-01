package markdown_test

import (
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
)

func TestComment(t *testing.T) {
	t.Parallel()
	link := func(address, label string) string {
		return `<a href="` + address + `" rel="nofollow ugc">` + label + "</a>"
	}
	smile := `<img src="/static/img/smilies/smile.gif" alt=":smile:" width="20" height="24">`
	for _, tt := range []struct{ name, text, want string }{
		{"formats", "Идём\nв **горы** _и_ ~~домой~~", "<p>Идём<br>в <strong>горы</strong> <em>и</em> <del>домой</del></p>"},
		{"paragraphs", "a\n\n\nb", "<p>a</p><p>b</p>"},
		{"blocks", "- a\n- b\n\n> c", "<ul><li>a</li><li>b</li></ul><blockquote><p>c</p></blockquote>"},
		{"no subheadings", "# a\n#b\nc\n---", "<p># a<br>#b<br>c<br>---</p>"},
		{"HTML", `<b onclick="x">&amp;</b>`, "<p>&lt;b onclick=&quot;x&quot;&gt;&amp;&lt;/b&gt;</p>"},
		{"named link", "[карта](https://a.b/c) [x](javascript:alert)", "<p>" + link("https://a.b/c", "карта") + " x</p>"},
		{"address", "Карта: https://example.org/a?b=1&c=2.", "<p>Карта: " + link("https://example.org/a?b=1&amp;c=2", "https://example.org/a?b=1&amp;c=2") + ".</p>"},
		{"address in brackets", "(см. https://ru.wikipedia.org/wiki/Уфа_(река))!", "<p>(см. " + link("https://ru.wikipedia.org/wiki/%D0%A3%D1%84%D0%B0_(%D1%80%D0%B5%D0%BA%D0%B0)", "https://ru.wikipedia.org/wiki/Уфа_(река)") + ")!</p>"},
		{"two addresses", "HTTP://a.b, http://c.d", "<p>" + link("HTTP://a.b", "HTTP://a.b") + ", " + link("http://c.d", "http://c.d") + "</p>"},
		{"address with a quote", `https://a.b/"onclick="x`, "<p>" + link("https://a.b/", "https://a.b/") + "&quot;onclick=&quot;x</p>"},
		{"no addresses", "javascript:alert(1) ftp://a.b https:// http://:80 www.a.b", "<p>javascript:alert(1) ftp://a.b https:// http://:80 www.a.b</p>"},
		{"smiley in an address", "https://a.b/:smile:x", "<p>" + link("https://a.b/:smile:x", "https://a.b/:smile:x") + "</p>"},
		{"unknown smiley", "12:nothing:smile: :SMILE:", "<p>12:nothing" + smile + " :SMILE:</p>"},
		{"image", "![a](https://b.c/d.png)", "<p>" + link("https://b.c/d.png", "a") + "</p>"},
		{"photo of a topic", "![](photo:" + photo + ")", "<p>photo:" + photo + "</p>"},
		{"smileys", ":smile::smile: :nothing: :)", "<p>" + smile + smile + " :nothing: :)</p>"},
	} {
		if got := markdown.Comment(tt.text); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", tt.name, got, tt.want)
		}
	}
}
