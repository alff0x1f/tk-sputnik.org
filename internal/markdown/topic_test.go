package markdown_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
)

const photo = "0123456789abcdef0123456789abcdef"

func TestTopic(t *testing.T) {
	t.Parallel()
	link := func(address, label string) string {
		return `<a href="` + address + `" rel="nofollow ugc">` + label + "</a>"
	}
	for _, tt := range []struct{ name, source, want string }{
		{"formats", "**a** _b_ ~~c~~ *d*", "<p><strong>a</strong> <em>b</em> <del>c</del> <em>d</em></p>"},
		{"headings", "# a\n\n###### b #\n\nc\n---", "<h2>a</h2><h2>b</h2><p>c<br>---</p>"},
		{"line breaks", "a\\\nb\nc\n\\\nd\n\n&nbsp;\n\ne", "<p>a<br>b<br>c<br><br>d</p><p>\u00a0</p><p>e</p>"},
		{"nested lists", "- a\n  - b\n\n    c\n  - d\n- e\n\n* f", "<ul><li>a<ul><li><p>b</p><p>c</p></li><li><p>d</p></li></ul></li><li>e</li></ul><ul><li>f</li></ul>"},
		{"numbers", "3. a\n4. b\n\n1) c", `<ol start="3"><li>a</li><li>b</li></ol><ol><li>c</li></ol>`},
		{"quotes", "> a\n>\n> > b\n\n> c", "<blockquote><p>a</p><blockquote><p>b</p></blockquote></blockquote><blockquote><p>c</p></blockquote>"},
		{"bold in a word", "сло**во** &#1072;**«б»**&#1074; **_г_**", "<p>сло<strong>во</strong> а<strong>«б»</strong>в <strong><em>г</em></strong></p>"},
		{"escaped marks", `\*a\* \_b\_ \~\~c\~\~ \[d\](e) \<f\> 1\. \# \&amp; \:smile:`, "<p>*a* _b_ ~~c~~ [d](e) &lt;f&gt; 1. # &amp;amp; :smile:</p>"},
		{"no code", "`a *b*`\n\n    c\n\n```\nd\n```", "<p>`a <em>b</em>`</p><p>c</p><p>```<br>d<br>```</p>"},
		{"no references", "[a]: b\n\n[c][a]", "<p>[a]: b</p><p>[c][a]</p>"},
		{"spaces", "&#32; a  b", "<p>  a  b</p>"},
		{"HTML", "<b onclick=\"x\">a</b>\n\n<script>alert(1)</script>\n\n<!-- b -->", "<p>&lt;b onclick=&quot;x&quot;&gt;a&lt;/b&gt;</p><p>&lt;script&gt;alert(1)&lt;/script&gt;</p><p>&lt;!-- b --&gt;</p>"},
		{"links", "[a](https://b.c \"d\") <https://e.f> [g](mailto:h@i.j) <k@l.m>", "<p>" + link("https://b.c", "a") + " " + link("https://e.f", "https://e.f") + " " + link("mailto:h@i.j", "g") + " " + link("mailto:k@l.m", "k@l.m") + "</p>"},
		{"addresses", "https://a.b/c_d_e, **http://f.g** (https://h.i)", "<p>" + link("https://a.b/c_d_e", "https://a.b/c_d_e") + ", <strong>" + link("http://f.g", "http://f.g") + "</strong> (" + link("https://h.i", "https://h.i") + ")</p>"},
		{"escaped quote in an address", `[a](https://b.c/"onclick="x)`, "<p>" + link("https://b.c/%22onclick=%22x", "a") + "</p>"},
		{"dangerous links", "[a](javascript:alert(1)) [b](java&#115;cript:c) [d](/e) [f](data:text/html,g) <javascript:h> [i](\\javascript\\:j) [k](JAVASCRIPT:l)",
			"<p>a b d f &lt;javascript:h&gt; i k</p>"},
		{"links in links", "[a https://b.c <https://d.e>](https://f.g)", "<p>" + link("https://f.g", "a https://b.c https://d.e") + "</p>"},
		{"images from other servers", "![a](https://b.c/d.png) ![](https://e.f) ![g](/h.png) ![](data:i) [![j](https://k.l)](https://m.n)",
			"<p>" + link("https://b.c/d.png", "a") + " " + link("https://e.f", "https://e.f") + " g data:i " + link("https://m.n", "j") + "</p>"},
		{"smileys", "a:smile: :nothing:", `<p>a<img src="/static/img/smilies/smile.gif" alt=":smile:" width="20" height="24"> :nothing:</p>`},
		{"photos", "![](photo:" + photo + ") ![a](photo:x\" onerror=\"b)", `<p><img data-photo="` + photo + `"> ![a](photo:x&quot; onerror=&quot;b)</p>`},
		{"photo in a link", "[a **![](photo:" + photo + ")**](https://b.c)", `<p>a <strong><img data-photo="` + photo + `"></strong></p>`},
		{"empty", "", ""},
	} {
		if got := markdown.Topic(tt.source, markdown.EditorPhoto); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", tt.name, got, tt.want)
		}
	}
}

func TestPhotos(t *testing.T) {
	t.Parallel()
	second := strings.Repeat("a", 32)
	source := "![](photo:" + second + ")\n\n![](photo:" + photo + ") ![](photo:" + second + ") \\![](photo:" + strings.Repeat("b", 32) + ")"
	if got := markdown.Photos(source); !slices.Equal(got, []string{second, photo}) {
		t.Errorf("photos %q", got)
	}
}

func TestIsBlank(t *testing.T) {
	t.Parallel()
	for source, want := range map[string]bool{"": true, "&nbsp;\n\n>\n\n-": true, "\u200b": true, "****": false, ":smile:": false,
		"![](photo:" + photo + ")": false, "> a": false} {
		if got := markdown.IsBlank(markdown.Topic(source, markdown.EditorPhoto)); got != want {
			t.Errorf("%q: %t, want %t", source, got, want)
		}
	}
}

// Without a limit for its work, a parser of this package needs 20 seconds for such a text.
func TestSlowTopics(t *testing.T) {
	t.Parallel()
	for _, part := range []string{":", ":a", "https://a.", " https://a*", "h"} {
		source := strings.Repeat(part, 50000/len(part))
		start := time.Now()
		markdown.Topic(source, markdown.EditorPhoto)
		if spent := time.Since(start); spent > 10*time.Second {
			t.Errorf("%q: %v", part, spent)
		}
	}
}
