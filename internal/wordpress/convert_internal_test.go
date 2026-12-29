package wordpress

import (
	"slices"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

// testSources knows all files with "no" out of the name, the post "pohod" with the ID 5 and the forum topic 7.
func testSources() Sources {
	known := func(address string) bool { return !strings.Contains(address, "/no") }
	return Sources{
		Photo: func(address string) (Photo, bool) {
			name := address[strings.LastIndex(address, "/")+1:]
			return Photo{"/o/" + name, Picture{"/m/" + name, 640, 480}, Picture{"/t/" + name, 427, 320}}, known(address)
		},
		Document: func(address string) (string, bool) {
			return "/d/" + address[strings.LastIndex(address, "/")+1:], known(address)
		},
		Post: func(name string, id int64) (string, bool) { return "/topics/50/", name == "pohod" || id == 5 },
		Forum: func(targets []phpbb.Target) (string, bool) {
			return "/topics/70/", slices.Contains(targets, phpbb.Target{Kind: phpbb.TargetTopic, ID: 7})
		},
	}
}

func medium(name string) string {
	return `<a href="/o/` + name + `"><img src="/m/` + name + `" width="640" height="480" alt="" loading="lazy"></a>`
}

func tile(name string) string {
	return `<a href="/o/` + name + `"><img src="/t/` + name + `" width="427" height="320" alt="" loading="lazy"></a>`
}

func googleTile(name string) string {
	return `<a href="https://lh3.ggpht.com/a/b/c/d/s1200/` + name + `"><img src="https://lh3.ggpht.com/a/b/c/d/s144-c/` + name + `"></a>`
}

func link(href, text string) string {
	return `<a href="` + href + `" rel="nofollow ugc">` + text + "</a>"
}

func TestConvert(t *testing.T) {
	t.Parallel()
	const (
		files = "http://www.veloufa.ru/wp-content/uploads/"
		img   = `<img src="` + files + `a.jpg">`
	)
	album := attachments{
		byID: map[int64]attachment{1: {1, 9, "1.jpg", "Первый <b>день</b>", ""}, 2: {2, 9, "2.jpg", "", ""}, 3: {3, 9, "3.pdf", "", ""}},
	}
	album.byParent = map[int64][]attachment{9: {album.byID[1], album.byID[2], album.byID[3]}}
	captioned := "<figure>" + tile("1.jpg") + "<figcaption>Первый день</figcaption></figure>"

	tests := []struct{ name, source, want string }{
		{"paragraphs", "Раз\r\nдва\r\n\r\n&nbsp;\r\n\r\nтри<!--more-->", "<p>Раз<br>два</p><p>три</p>"},
		{"emphasis over paragraphs", "<strong>Раз\n\nдва</strong> три", "<p><strong>Раз</strong></p><p><strong>два</strong> три</p>"},
		{"empty emphasis", "а<strong></strong><em> </em>б", "<p>а б</p>"},
		{"headings", "<h1>А</h1><h3 style='x'>Б</h3>текст", "<h2>А</h2><h3>Б</h3><p>текст</p>"},
		{"lists", "<ul>\n<li>а</li>\n<li>б<ol><li>в</li></ol></li>\n</ul>", "<ul><li>а</li><li><p>б</p><ol><li>в</li></ol></li></ul>"},
		{"list in a list", "<ul><ul><li>а</li></ul></ul>", `<ul><li class="post-no-mark"><ul><li>а</li></ul></li></ul>`},
		{"table", `<table width="900"><tr><td colspan="2" onclick="x()">а</td><td colspan="999"></td></tr><tr><td> </td></tr></table>`,
			`<div class="post-table"><table><tr><td colspan="2">а</td><td></td></tr></table></div>`},
		{"quote and code", "<blockquote>а\n\nб</blockquote><pre>x\n\n  &lt;y&gt;</pre><code>z</code>", "<blockquote><p>а</p><p>б</p></blockquote><pre>x\n\n  &lt;y&gt;</pre><p><code>z</code></p>"},
		{"unknown tag", "<font color=red>а</font> <blink>б</blink>", "<p>а б</p>"},
		{"broken tags", "<p><b>а<p>б</b></i></div>в", "<p><b>а</b></p><p><b>б</b>в</p>"},

		{"image", img, "<figure>" + medium("a.jpg") + "</figure>"},
		{"image in a text", "до " + img + " после", "<p>до</p><figure>" + medium("a.jpg") + "</figure><p>после</p>"},
		{"smaller copy", `<a href="` + files + `a.jpg"><img src="` + files + `a-500x300.jpg" width="500"></a>`, "<figure>" + medium("a.jpg") + "</figure>"},
		{"single small image", googleTile("a.jpg"), "<figure>" + medium("a.jpg") + "</figure>"},
		{"tiles", googleTile("a.jpg") + "&nbsp;\n" + googleTile("b.jpg"), `<div class="post-tiles">` + tile("a.jpg") + tile("b.jpg") + "</div>"},
		{"image with a page", `<a href="http://a.example/x"><img src="` + files + `a.jpg" width="100"></a>`,
			"<figure>" + link("http://a.example/x", strings.TrimSuffix(strings.TrimPrefix(medium("a.jpg"), `<a href="/o/a.jpg">`), "</a>")) + "</figure>"},
		{"image without a file", `<img src="http://a.example/no.jpg">`, "<p>" + link("http://a.example/no.jpg", "Изображение (a.example)") + "</p>"},
		{"image without an address", `а<img alt=""><img src="javascript:x">`, "<p>а</p>"},
		{"smiley", `а<img src="http://forum.veloufa.ru/images/smilies/smile.gif" alt=":)">б`, "<p>а :) б</p>"},

		{"caption", `[caption id="x" width="300"]<a href="` + files + `a.jpg">` + img + `</a> Мы <i>тут</i>[/caption]`,
			"<figure>" + medium("a.jpg") + "<figcaption>Мы <i>тут</i></figcaption></figure>"},
		{"caption in an attribute", `[caption caption="&quot;Котелки&quot; &amp; шлем"]` + img + "[/caption]",
			"<figure>" + medium("a.jpg") + "<figcaption>&#34;Котелки&#34; &amp; шлем</figcaption></figure>"},
		{"caption without an end", "[caption width=\"3\"]" + img + " текст", "<figure>" + medium("a.jpg") + "</figure><p>текст</p>"},
		{"gallery", "до[gallery]", `<p>до</p><div class="post-tiles">` + captioned + tile("2.jpg") + "</div>"},
		{"gallery with IDs", `[gallery columns="2" ids="2,1,77"]`, `<div class="post-tiles">` + tile("2.jpg") + captioned + "</div>"},
		{"gallery without some", `[gallery exclude="1"][gallery exclude="1"]`, `<div class="post-tiles">` + tile("2.jpg") + tile("2.jpg") + "</div>"},
		{"gallery in a link", `<a href="http://a.example/">[gallery exclude="1"]</a>текст`, "<figure>" + medium("2.jpg") + "</figure><p>текст</p>"},
		{"toggle and spoiler", "[toggle title = \"Трек\"]а\n\n[spoiler title='Б']в[/spoiler][/toggle]г",
			"<details><summary>Трек</summary><p>а</p><details><summary>Б</summary><p>в</p></details></details><p>г</p>"},
		{"toggle without a title", "[toggle]а[/toggle]", "<details><summary>Подробнее</summary><p>а</p></details>"},
		{"wrong order of ends", "[toggle title=\"А\"]а[spoiler title=\"Б\"]б[/toggle]в[/spoiler]", "<details><summary>А</summary><p>аБб</p></details><p>в</p>"},
		{"box and columns", "[box]а[/box][one_half]б[/one_half][one_half_last]в[/one_half_last]", "<p>а</p><p>б</p><p>в</p>"},
		{"end of a box in a list", "[box]<ul><li><p>а[/box]</p></li></ul>б", "<ul><li>а</li></ul><p>б</p>"},
		{"map", `[map style="x" kml="` + files + `a.kml"]`, `<p><a href="/d/a.kml" download="a.kml">Карта: a.kml</a></p>`},
		{"map with escaped quotes", `[map gpx=&quot;` + files + `a.gpx&quot;]`, `<p><a href="/d/a.gpx" download="a.gpx">Карта: a.gpx</a></p>`},
		{"map of another server", `[map kml="https://maps.example/kml?a=1&amp;b=2"]`, "<p>" + link("https://maps.example/kml?a=1&amp;b=2", "Карта: maps.example") + "</p>"},
		{"map of a place", `[map address="Уфа, Айская"]`, "<p>Карта: Уфа, Айская</p>"},
		{"document", `[gview file="http://static.veloufa.ru/files/a.pdf"]`, `<p><a href="/d/a.pdf" download="a.pdf">Документ: a.pdf</a></p>`},
		{"album", `[peg-gallery album="http://picasaweb.google.com/x" ]`, "<p>" + link("http://picasaweb.google.com/x", "Фотоальбом: picasaweb.google.com") + "</p>"},
		{"unknown shortcode", `[form id="1"]а[/form] [EN] [2] [мы]`, "<p>а [EN] [2] [мы]</p>"},

		{"YouTube", `<iframe src="//www.youtube.com/embed/Ab-1?rel=0"></iframe>`, "<p>" + link("https://www.youtube.com/watch?v=Ab-1", "Видео на YouTube") + "</p>"},
		{"Vimeo", `<iframe src="//player.vimeo.com/video/12"></iframe>`, "<p>" + link("https://vimeo.com/12", "Видео на Vimeo") + "</p>"},
		{"map in a frame", `<iframe src="http://maps.google.ru/maps/ms?msid=1&output=embed"></iframe>`, "<p>" + link("http://maps.google.ru/maps/ms?msid=1", "Карта: maps.google.ru") + "</p>"},
		{"form in a frame", `<iframe src="https://docs.example/viewform?embedded=true"></iframe>`, "<p>" + link("https://docs.example/viewform", "Страница на другом сайте: docs.example") + "</p>"},
		{"object", `<object><param name="movie" value="http://www.youtube.com/v/Q1?x"><embed src="http://www.youtube.com/v/Q1?x"></object>`, "<p>" + link("https://www.youtube.com/watch?v=Q1", "Видео на YouTube") + "</p>"},

		{"other link", `<a href="http://a.example/?a=1&b=2" target="_blank">а</a>`, "<p>" + link("http://a.example/?a=1&amp;b=2", "а") + "</p>"},
		{"email", `<a href="mailto:a@b.example">а</a>`, `<p><a href="mailto:a@b.example" rel="nofollow">а</a></p>`},
		{"post", `<a href="http://old.veloufa.ru/pohod/">а</a> <a href="http://veloufa.ru/?p=5">б</a> <a href="http://veloufa.ru/2010/05/pohod/">в</a>`,
			`<p><a href="/topics/50/">а</a> <a href="/topics/50/">б</a> <a href="/topics/50/">в</a></p>`},
		{"forum", `<a href="http://www.veloufa.ru/forum/viewtopic.php?f=1&t=7">а</a> <a href="http://old.veloufa.ru/forum/viewtopic.php?t=7">б</a>`,
			`<p><a href="/topics/70/">а</a> <a href="/topics/70/">б</a></p>`},
		{"address as the text", `<a href="http://www.veloufa.ru/pohod/">http://veloufa.ru/pohod</a>`, `<p><a href="/topics/50/">/topics/50/</a></p>`},
		{"address in the text", "см. http://veloufa.ru/pohod/, http://a.example/x.", `<p>см. <a href="/topics/50/">/topics/50/</a>, ` + link("http://a.example/x", "http://a.example/x") + ".</p>"},
		{"linked file", `<a href="` + files + `a.doc">а</a> <a href="` + files + `b.jpg">б</a>`, `<p><a href="/d/a.doc" download="a.doc">а</a> <a href="/o/b.jpg">б</a></p>`},
		{"address of a document as the text", files + "a.pdf", `<p><a href="/d/a.pdf" download="a.pdf">a.pdf</a></p>`},
		{"lost page", `<a href="http://veloufa.ru/nowhere/">а</a>`, "<p>" + link("http://veloufa.ru/nowhere/", "а") + "</p>"},

		{"script and style", "а<script>x()</script><style>p{}</style>б", "<p>аб</p>"},
		{"script link", `<a href="javascript:x()">а</a><a href=" JaVa&#10;Script:x()">б</a><a href="data:text/html,x">в</a>`, "<p>абв</p>"},
		{"event attributes", `<p onclick="x()"><strong onmouseover="x()">а</strong></p>`, "<p><strong>а</strong></p>"},
		{"quotes in attributes", `<a href='http://a.example/"><script>x</script>'>а</a>`, "<p>" + link("http://a.example/&#34;&gt;&lt;script&gt;x&lt;/script&gt;", "а") + "</p>"},
		{"quotes in an image", `<img alt='"><script>' src="` + files + `a.jpg">`,
			`<figure><a href="/o/a.jpg"><img src="/m/a.jpg" width="640" height="480" alt="&#34;&gt;&lt;script&gt;" loading="lazy"></a></figure>`},
		{"tags in a title", `[toggle title="<script>x</script>&lt;b&gt;"]а[/toggle]`, "<p>[toggle title=&#34;&lt;b&gt;&#34;]а</p>"},
		{"escaped tags in a title", `[toggle title="&lt;script&gt;"]а[/toggle]`, "<details><summary>&lt;script&gt;</summary><p>а</p></details>"},
		{"own element in the source", `<wp-code name="gallery" value="">а</wp-code><details open ontoggle="x()"><summary onclick="x()">б</summary>в</details>`,
			`<div class="post-tiles">` + captioned + tile("2.jpg") + "</div><details><summary>б</summary><p>в</p></details>"},
	}
	for _, tt := range tests {
		got, _, err := testSources().Convert(Text{PostID: 9, Source: tt.source}, album)
		if err != nil || got != tt.want {
			t.Errorf("%s: %v\n got %s\nwant %s", tt.name, err, got, tt.want)
		}
	}
}

func TestConvertVideoAndProblems(t *testing.T) {
	t.Parallel()
	got, problems, err := testSources().Convert(Text{Video: "http://www.youtube.com/v/Q1?version=3", Source: `а [form id="1"] <img src="http://a.example/no.jpg"> ` +
		`<a href="http://veloufa.ru/nowhere/">б</a> <a href="http://forum.veloufa.ru/viewtopic.php?t=8">в</a>`}, attachments{})
	if err != nil {
		t.Fatal(err)
	}
	if want := "<p>" + link("https://www.youtube.com/watch?v=Q1", "Видео на YouTube") + "</p><p>а"; !strings.HasPrefix(got, want) {
		t.Errorf("got %s, want the video first", got)
	}
	if !slices.Equal(problems.Codes, []string{"form"}) || !slices.Equal(problems.Images, []string{"http://a.example/no.jpg"}) ||
		!slices.Equal(problems.Links, []string{"http://veloufa.ru/nowhere/", "http://forum.veloufa.ru/viewtopic.php?t=8"}) {
		t.Errorf("problems %+v", problems)
	}
}
