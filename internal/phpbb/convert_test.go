package phpbb_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

// resolve knows the post 123, the topic 5 with 31 posts and the forum 7.
func resolve(targets []phpbb.Target) (string, bool) {
	for _, t := range targets {
		switch t {
		case phpbb.Target{Kind: phpbb.TargetPost, ID: 123}:
			return "/posts/123/", true
		case phpbb.Target{Kind: phpbb.TargetStart, ID: 5, Start: 30}:
			return "/posts/530/", true
		case phpbb.Target{Kind: phpbb.TargetTopic, ID: 5}:
			return "/topics/5/", true
		case phpbb.Target{Kind: phpbb.TargetForum, ID: 7}:
			return "/channels/7/", true
		}
	}
	return "", false
}

const (
	ext   = ` rel="nofollow ugc"`
	smile = `<img src="/static/img/smilies/smile.gif" alt=":)" width="20" height="24">`
)

func marker(code, file string) string {
	return "<!-- s" + code + ` --><img src="{SMILIES_PATH}/` + file + `" alt="` + code + `" title="x" /><!-- s` + code + " -->"
}

func magic(kind, address, text string) string {
	return "<!-- " + kind + ` --><a class="postlink" href="` + address + `">` + text + "</a><!-- " + kind + " -->"
}

func TestConvert(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, source, want string }{
		{"text", "\nРаз &amp; два\r\n&quot;три&quot; &lt;b&gt;\n", "Раз &amp; два<br>&#34;три&#34; &lt;b&gt;"},
		{"simple tags", "[b:u1]а[/b:u1][i:u1]б[/i:u1][u:u1]в[/u:u1][del:u1]г[/del:u1]", "<b>а</b><i>б</i><u>в</u><del>г</del>"},
		{"tags without the UID", "[b]а[/b] [b:u2]б[/b:u2] [ map ]", "[b]а[/b] [b:u2]б[/b:u2] [ map ]"},
		{"UID two times", "[b:u1:u1]а[/b:u1]", "<b>а</b>"},
		{"center", "а\n[center:u1]б[/center:u1]\nв", `а<div class="post-center">б</div>в`},
		{"size", "[size=80:u1]а[/size:u1][size=150:u1]б[/size:u1][size=100:u1]в[/size:u1][size=x:u1]г[/size:u1]",
			`<span class="post-small">а</span><span class="post-large">б</span>вг`},
		{"mobile mark", "[quote:u1]а\n\n[size=80:u1][b:u1][i:u1][ Post made via Mobile Device ][/i:u1][/b:u1][/size:u1] [img:u1]http&#58;//a&#46;example/images/mobile&#46;png[/img:u1][/quote:u1]\nб\n\n[size=80:u1][b:u1][i:u1][ Сообщение оставлено с мобильного устройства ][/i:u1][/b:u1][/size:u1] [img:u1]http&#58;//a&#46;example/images/mobile&#46;png[/img:u1]", "<blockquote>а</blockquote>б"},
		{"text after a mobile mark", "а\n[size=80:u1][b:u1][i:u1][ Сообщение оставлено с мобильного устройства ][/i:u1][/b:u1][/size:u1] [img:u1]http&#58;//a&#46;example/images/mobile&#46;png[/img:u1]\nб", "а<br>б"},
		{"only a mobile mark", "[size=80:u1][b:u1][i:u1][ Сообщение оставлено с мобильного устройства ][/i:u1][/b:u1][/size:u1] [img:u1]http&#58;//a&#46;example/images/mobile&#46;png[/img:u1]", ""},
		{"changed mobile mark", "[size=80:u1][b:u1][i:u1][ Сообщение прилетело ][/i:u1][/b:u1][/size:u1]", `<span class="post-small"><b><i>[ Сообщение прилетело ]</i></b></span>`},
		{"color", "[color=#FF0000:u1]а[/color:u1]", "а"},
		{"code", "[code:u1]\n&lt;a&gt;  &#91;b&#93;\n[b:u1]б[/b:u1]" + marker(":)", "smile.gif") + "[/code:u1]", "<pre><code>&lt;a&gt;  [b]\n[b]б[/b]:)</code></pre>"},
		{"list", "[list:u1]\n[*:u1]а[/*:m:u1]\n[*:u1]б[/*:m:u1][/list:u:u1]", "<ul><li>а</li><li>б</li></ul>"},
		{"ordered list with open items", "[list=1:u1][*:u1]а\n[*:u1]б[/list:o:u1]", "<ol><li>а</li><li>б</li></ol>"},
		{"list in a list", "[list:u1][*:u1]а[list:u1][*:u1]б[/*:m:u1][/list:u:u1][/*:m:u1][/list:u:u1]", "<ul><li>а<ul><li>б</li></ul></li></ul>"},
		{"list without items", "[list:u1]а\nб[/list:u:u1]", `<ul><li class="post-no-mark">а<br>б</li></ul>`},
		{"item without a list", "а[*:u1]б[/*:m:u1]", "а<br>• б"},
		{"quote", "[quote:u1]а[/quote:u1]\nб", "<blockquote>а</blockquote>б"},
		{"quotes with authors", `[quote=&quot;Ан &lt;я&gt; [Bot]&quot;:u1][quote=&quot;[color=#BF0040:u1]Юл[/color:u1]&quot;:u1]а[/quote:u1]б[/quote:u1]`,
			"<blockquote><cite>Ан &lt;я&gt; [Bot]</cite><blockquote><cite>Юл</cite>а</blockquote>б</blockquote>"},
		{"author with a bracket", `[quote=&quot;а]б&quot;:u1]в[/quote:u1]`, "<blockquote><cite>а]б</cite>в</blockquote>"},
		{"author on two lines", "[quote=&quot;от Анна " + magic("e", "mailto:a@b.example", "a@b.example") + "\nтема&quot;:u1]в[/quote:u1]", "<blockquote><cite>от Анна a@b.example\nтема</cite>в</blockquote>"},
		{"false quote before a real one", `[quote=&quot;а]б [quote=&quot;в&quot;:u1]г[/quote:u1]`, `[quote=&#34;а]б <blockquote><cite>в</cite>г</blockquote>`},
		{"spoiler", "[spoiler=План:b::u1]а[/spoiler:u1][spoiler=:u1]б[/spoiler:u1]",
			"<details><summary>План:b:</summary>а</details><details><summary>Спойлер</summary>б</details>"},
		{"url", "[url=https&#58;//a&#46;example/?x=1&amp;y=&quot;:u1]т[b:u1]е[/b:u1][/url:u1] [url:u1]http&#58;//b&#46;example[/url:u1]",
			`<a href="https://a.example/?x=1&amp;y=&#34;"` + ext + `>т<b>е</b></a> <a href="http://b.example"` + ext + `>http://b.example</a>`},
		{"link in a link", "[url=http://a.example:u1]а " + magic("m", "http://b.example", "б") + "[/url:u1]", `<a href="http://a.example"` + ext + `>а б</a>`},
		{"empty url", "[url=http://a.example:u1][/url:u1]", `<a href="http://a.example"` + ext + `>http://a.example</a>`},
		{"other schemes", "[url=javascript:alert(1):u1]а[/url:u1] [url=ftp://a.example:u1]б[/url:u1] [url:u1]data:text/html,x[/url:u1]",
			"а (javascript:alert(1)) б (ftp://a.example) data:text/html,x"},
		{"magic links", magic("m", "http://a.example/long", "http://a.exa ... /long") + magic("w", "http://www.a.example", "www.a.example") +
			magic("e", "mailto:a@b.example", "a@b.example") + magic("m", " javascript:x", "в"),
			`<a href="http://a.example/long"` + ext + `>http://a.exa ... /long</a><a href="http://www.a.example"` + ext +
				`>www.a.example</a><a href="mailto:a@b.example" rel="nofollow">a@b.example</a>в`},
		{"email", "[email:u1]a@b&#46;example[/email:u1] [email=a@b.example:u1]мне[/email:u1] [email:u1]нет[/email:u1]",
			`<a href="mailto:a@b.example" rel="nofollow">a@b.example</a> <a href="mailto:a@b.example" rel="nofollow">мне</a> нет`},
		{"image", "[img:u1]http&#58;//i&#46;example/a.jpg[/img:u1] [img:u1]a.jpg[/img:u1]", lostPicture("i.example") + " a.jpg"},
		{"media", "[youtube:u1]http://www.youtube.com/watch?v=x[/youtube:u1] [vk:u1]https://vk.com/a[/vk:u1] [map:u1]54.7,55.9&#40;ТК&#41;[/map:u1] [spot:u1]#[/spot:u1]",
			`<a href="http://www.youtube.com/watch?v=x"` + ext + `>http://www.youtube.com/watch?v=x</a> <a href="https://vk.com/a"` + ext + `>https://vk.com/a</a> 54.7,55.9(ТК) #`},
		{"smilies", marker(":)", "smile.gif") + marker(":&quot;&quot;:", "../x.gif"), smile + ":&#34;&#34;:"},
		{"crossed tags", "[b:u1]а[i:u1]б[/b:u1]в[/i:u1]г", "<b>а<i>б</i></b><i>в</i>г"},
		{"end without a start", "а[/b:u1]б[/quote:u1]в", "абв"},
		{"open tags", "[b:u1]а[quote:u1]б [url:u1]в [code:u1]г", "<b>а<blockquote>б в г</blockquote></b>"},
		{"unknown tag", "[foo=1:u1]а [b:u1]б[/b:u1][/foo:u1]", "[foo=1]а <b>б</b>[/foo]"},
		{"broken markers", "<!-- m -->а<!-- s:) -->б<!-- ia0 -->", "аб"},
		{"raw HTML", `<p onclick="x">а</p><script src="http://a.example">б</script><strong>в</strong><a href="javascript:x">г</a><!--more--><img src=x>` +
			`<a href="http://a.example/&quot;onclick=x">д</a><br><br><br><br>е`,
			`а<br>б<b>в</b>г (javascript:x)<a href="http://a.example/&#34;onclick=x"` + ext + `>д</a><br><br>е`},
		{"quotes in attributes", "[url=http://a.example/&quot; onclick=&quot;x:u1]а[/url:u1][quote=&quot;&quot;&gt;&lt;script&gt;&quot;:u1]б[/quote:u1]",
			`<a href="http://a.example/&#34; onclick=&#34;x"` + ext + `>а</a><blockquote><cite>&#34;&gt;&lt;script&gt;</cite>б</blockquote>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, problems := phpbb.Convert(phpbb.Text{Source: tt.source, UID: "u1"}, resolve)
			expect(t, "HTML", got, tt.want)
			if wantTags := map[bool]int{true: 1}[tt.name == "unknown tag"]; len(problems.Tags) != wantTags || len(problems.Links) != 0 {
				t.Errorf("problems %+v", problems)
			}
		})
	}
}

func TestInternalLinks(t *testing.T) {
	t.Parallel()
	const host = "http://forum.veloufa.ru/"
	tests := []struct{ address, want string }{
		{host + "viewtopic.php?f=7&t=5&p=123#p123", "/posts/123/"},
		{host + "viewtopic.php?p=123", "/posts/123/"},
		{host + "viewtopic.php?t=5#p123", "/posts/123/"},
		{host + "viewtopic.php?p=99#p123", "/posts/123/"},
		{"http://www.veloufa.ru/forum/viewtopic.php?p=123#123", "/posts/123/"},
		{"https://veloufa.ru/forum/viewtopic.php?t=5&postdays=0&start=30", "/posts/530/"},
		{"http://VELOUFA.ru/viewtopic.php?t=5&start=60", "/topics/5/"},
		{host + "viewtopic.php?f=7&t=5&p=99", "/topics/5/"},
		{host + "viewtopic.php?f=7&amp;t=5", "/topics/5/"},
		{host + "viewtopic.php?f=7&t=99", "/channels/7/"},
		{host + "viewforum.php?f=7&t=5", "/channels/7/"},
		{host + "viewtopic.php?t=99", ""},
		{host + "viewtopic.php", ""},
		{host + "memberlist.php?t=5", ""},
		{"http://other.example/forum/viewtopic.php?t=5", ""},
		{"http://veloufa.ru.example/viewtopic.php?t=5", ""},
		{"http://veloufa.ru/gallery/viewtopic.php?t=5", ""},
	}
	var unresolved []string
	for _, tt := range tests {
		escaped := strings.ReplaceAll(tt.address, "&", "&amp;")
		path := tt.address[max(0, strings.Index(tt.address, "view")):]
		full, text := tt.want, tt.want
		if tt.want == "" {
			full = strings.ReplaceAll(tt.address, "&", "&amp;") + `"` + ext
			text = escaped
		} else {
			full += `"`
		}
		for source, wantText := range map[string]string{
			magic("m", escaped, escaped):                       text,
			"[url:u1]" + escaped + "[/url:u1]":                 text,
			"[url=" + escaped + ":u1]Отчёт[/url:u1]":           "Отчёт",
			"[url=" + escaped + ":u1]" + escaped + "[/url:u1]": text,
		} {
			got, problems := phpbb.Convert(phpbb.Text{Source: source, UID: "u1"}, resolve)
			expect(t, tt.address, got, `<a href="`+full+`>`+wantText+"</a>")
			unresolved = append(unresolved, problems.Links...)
		}
		if tt.want != "" {
			got, _ := phpbb.Convert(phpbb.Text{Source: magic("l", escaped, strings.ReplaceAll(path, "&", "&amp;"))}, resolve)
			expect(t, "local "+tt.address, got, `<a href="`+full+`>`+text+"</a>")
		}
	}
	slices.Sort(unresolved)
	expect(t, "links without a target", strings.Join(slices.Compact(unresolved), " "), host+"viewtopic.php "+host+"viewtopic.php?t=99")
}

func photo(name, comment string) phpbb.Attachment {
	return phpbb.Attachment{Name: name, Comment: comment, Address: "/forum-files/" + name, Size: 1,
		Preview: media.Image{Name: "s-" + name, Width: 427, Height: 320}}
}

func img(name string) string {
	return `<img src="/forum-files/s-` + name + `" width="427" height="320" alt="` + name + `" loading="lazy">`
}

func tag(number, name string) string {
	return "[attachment=" + number + ":u1]<!-- ia" + number + " -->" + name + "<!-- ia" + number + " -->[/attachment:u1]"
}

func TestAttachments(t *testing.T) {
	t.Parallel()
	a, b, c := photo("a.jpg", ""), photo("b.jpg", ""), photo("c.jpg", "Раз \"два\"\n<три>")
	link := func(name string) string { return `<a href="/forum-files/` + name + `">` + img(name) + "</a>" }
	caption := "<figcaption>Раз &#34;два&#34;<br>&lt;три&gt;</figcaption>"
	track := phpbb.Attachment{Name: "мой <1>.gpx", Address: "/forum-files/t.gpx", Size: 120 << 10}
	trackText := `<a href="/forum-files/t.gpx" download="мой &lt;1&gt;.gpx">мой &lt;1&gt;.gpx</a> · 120 КБ`
	lost, exe := phpbb.Attachment{Name: "l.jpg", IsLost: true}, phpbb.Attachment{Name: "p.exe"}
	described := track
	described.Comment = "Раз\nдва"
	second := a
	second.Address = "/forum-files/second.jpg"
	for _, tt := range []struct {
		name, source, want string
		attachments        []phpbb.Attachment
	}{
		{"photo in the text", "До\n\n" + tag("0", "a.jpg") + "\nпосле", "До<br><figure>" + link("a.jpg") + "</figure>после", []phpbb.Attachment{a}},
		{"photo with a caption", tag("0", "c.jpg"), "<figure>" + link("c.jpg") + caption + "</figure>", []phpbb.Attachment{c}},
		{"photo in a quote", "[quote:u1]Да\n" + tag("0", "a.jpg") + "[/quote:u1]Нет", "<blockquote>Да<figure>" + link("a.jpg") + "</figure></blockquote>Нет", []phpbb.Attachment{a}},
		{"photo in a link", "[url=http://a.example/:u1]" + tag("0", "a.jpg") + "[/url:u1]",
			`<a href="http://a.example/"` + ext + "><figure>" + img("a.jpg") + "</figure></a>", []phpbb.Attachment{a}},
		{"photo in a broken link", "[url=javascript:u1]" + tag("0", "a.jpg") + "[/url:u1]", "<figure>" + link("a.jpg") + "</figure> (javascript)", []phpbb.Attachment{a}},
		{"one photo below", "Текст\n", "Текст<figure>" + link("a.jpg") + "</figure>", []phpbb.Attachment{a}},
		{"photos and files below", "Текст", `Текст<div class="post-tiles">` + link("a.jpg") + "<figure>" + link("c.jpg") + caption + "</figure></div>" +
			`<ul class="post-files"><li>` + trackText + "</li><li>Вложение: l.jpg (файл не сохранился)</li><li>Вложение: p.exe</li></ul>",
			[]phpbb.Attachment{exe, c, lost, a, track}},
		{"one photo below and others with a tag or lost", tag("2", "b.jpg"), "<figure>" + link("b.jpg") + "</figure><figure>" + link("a.jpg") + "</figure>" +
			`<ul class="post-files"><li>Вложение: l.jpg (файл не сохранился)</li></ul>`, []phpbb.Attachment{a, lost, b}},
		{"file in the text", "До\n" + tag("0", "мой &lt;1&gt;.gpx") + "\nпосле", `До<br><span class="post-attachment">` + trackText + "</span><br>после", []phpbb.Attachment{track}},
		{"file with a text", "", `<ul class="post-files"><li>` + trackText + " — Раз<br>два</li></ul>", []phpbb.Attachment{described}},
		{"file in a link", "[url=http://a.example/:u1]" + tag("0", "мой &lt;1&gt;.gpx") + "[/url:u1]",
			`<a href="http://a.example/"` + ext + `><span class="post-attachment">мой &lt;1&gt;.gpx · 120 КБ</span></a>`, []phpbb.Attachment{track}},
		{"lost file in the text", tag("0", "l.jpg"), `<span class="post-attachment">Вложение: l.jpg (файл не сохранился)</span>`, []phpbb.Attachment{lost}},
		{"unknown name", tag("0", "x &lt;1&gt;.jpg"), `<span class="post-attachment">Вложение: x &lt;1&gt;.jpg</span><figure>` + link("a.jpg") + "</figure>", []phpbb.Attachment{a}},
		{"wrong number", tag("1", "a.jpg") + tag("7", "b.jpg"), "<figure>" + link("a.jpg") + "</figure><figure>" + link("b.jpg") + "</figure>", []phpbb.Attachment{a, b}},
		{"the same photo two times", tag("0", "a.jpg") + tag("0", "a.jpg"), strings.Repeat("<figure>"+link("a.jpg")+"</figure>", 2), []phpbb.Attachment{a}},
		{"wrong numbers and the same name", tag("5", "a.jpg") + tag("6", "a.jpg"),
			"<figure>" + link("a.jpg") + `</figure><figure><a href="/forum-files/second.jpg">` + img("a.jpg") + "</a></figure>", []phpbb.Attachment{a, second}},
	} {
		got, _ := phpbb.Convert(phpbb.Text{UID: "u1", Source: tt.source, Attachments: tt.attachments}, resolve)
		expect(t, tt.name, got, tt.want)
	}
}

func lostPicture(host string) string {
	return `<span class="post-attachment">Изображение не сохранилось (` + host + ")</span>"
}

func TestPictures(t *testing.T) {
	t.Parallel()
	copied := func(name string, width, height int) phpbb.Attachment {
		return phpbb.Attachment{Name: "Изображение", Address: "/forum-files/" + name, Size: 1, Preview: media.Image{Name: "s-" + name, Width: width, Height: height}}
	}
	pictures := map[string]phpbb.Attachment{
		"http://i.example/a.jpg":    copied("a.jpg", 427, 320),
		"http://i.example/b.jpg":    copied("b.jpg", 320, 65),
		"http://i.example/icon.gif": copied("icon.gif", 468, 64),
		"http://i.example/full.jpg": copied("full.jpg", 427, 320),
	}
	img := func(name string, width, height int) string {
		return fmt.Sprintf(`<img src="/forum-files/s-%s" width="%d" height="%d" alt="Изображение" loading="lazy">`, name, width, height)
	}
	figure := func(name string, width, height int) string {
		return `<figure><a href="/forum-files/` + name + `">` + img(name, width, height) + "</a></figure>"
	}
	a, b, full, icon := figure("a.jpg", 427, 320), figure("b.jpg", 320, 65), figure("full.jpg", 427, 320), img("icon.gif", 468, 64)
	inLink := "<figure>" + img("a.jpg", 427, 320) + "</figure>"
	tag := func(name string) string { return "[img:u1]http://i.example/" + name + "[/img:u1]" }
	link := func(address, content string) string { return "[url=" + address + ":u1]" + content + "[/url:u1]" }
	const page = "http://a.example/ride"
	open := `<a href="` + page + `"` + ext + ">"
	lost := lostPicture("i.example")
	for _, tt := range []struct{ name, source, want, lost string }{
		{"normal", "До\n" + tag("a.jpg") + "\nпосле", "До" + a + "после", ""},
		{"in sequence", tag("a.jpg") + "\n" + tag("b.jpg"), a + b, ""},
		{"quote", "[quote:u1]Да\n" + tag("a.jpg") + "[/quote:u1]", "<blockquote>Да" + a + "</blockquote>", ""},
		{"HTML", `Да<br /><img src="http://i.example/a.jpg" />`, "Да" + a, ""},
		{"small", "До\n" + tag("icon.gif") + "\nпосле", "До<br>" + icon + "<br>после", ""},
		{"link to the full picture", "До\n" + link("http://i.example/full.jpg", tag("a.jpg")) + "\nпосле", "До" + full + "после", ""},
		{"link to a dead full picture", link("http://i.example/gone.jpg", tag("a.jpg")), a, ""},
		{"small in a link to itself", link("http://i.example/icon.gif", tag("icon.gif")), icon, ""},
		{"page of a picture host", link("http://radikal.ru/x", tag("a.jpg")), a, ""},
		{"text in a link that disappears", link("http://radikal.ru/x", tag("a.jpg")+"Вид [b:u1]сверху[/b:u1]"), a + "Вид <b>сверху</b>", ""},
		{"other link", "До\n" + link(page, tag("a.jpg")) + "\nпосле", "До" + open + inLink + "</a>после", ""},
		{"small in another link", link(page, tag("icon.gif")), open + icon + "</a>", ""},
		{"text in another link", link(page, tag("a.jpg")+"Поездка") + "\nпосле", open + inLink + "Поездка</a><br>после", ""},
		{"two pictures and a file", link("http://i.example/full.jpg", tag("a.jpg")+tag("a.jpg")), `<a href="http://i.example/full.jpg"` + ext + ">" + inLink + inLink + "</a>", ""},
		{"broken link", link("javascript:x", tag("a.jpg")), a + " (javascript:x)", ""},
		{"dead", "До\n" + tag("x.jpg") + "\nпосле", "До<br>" + lost + "<br>после", "http://i.example/x.jpg"},
		{"dead in a link to a file", link("http://other.example/y.jpg", tag("x.jpg")), lost, "http://i.example/x.jpg"},
		{"dead on a picture host", link("http://radikal.ru/x", tag("x.jpg")), lost, "http://i.example/x.jpg"},
		{"dead in another link", link(page, tag("x.jpg")), lost + " " + open + "a.example</a>", "http://i.example/x.jpg"},
		{"dead in another link with a text", link(page, "[b:u1]"+tag("x.jpg")+"[/b:u1]\n[i:u1]Поездка[/i:u1]"),
			lost + " " + open + "<b></b><br><i>Поездка</i></a>", "http://i.example/x.jpg"},
		{"dead and good in one link", link(page, tag("x.jpg")+tag("a.jpg")), lost + " " + open + inLink + "</a>", "http://i.example/x.jpg"},
		{"icon of a phone", "До [img:u1]http://a.example/images/mobile.png[/img:u1] после[img:u1]http://a.example/images/mobile.png[/img:u1]", "До  после", ""},
	} {
		got, problems := phpbb.Convert(phpbb.Text{UID: "u1", Source: tt.source, Pictures: pictures}, resolve)
		expect(t, tt.name, got, tt.want)
		expect(t, tt.name+": lost", strings.Join(problems.Pictures, " "), tt.lost)
	}
}

func TestFileSize(t *testing.T) {
	t.Parallel()
	for size, want := range map[int]string{1: "1 КБ", 1535: "1 КБ", 1536: "2 КБ", 1<<20 - 1: "1 МБ", 1 << 20: "1 МБ", 3 << 19: "1,5 МБ", 10 << 20: "10 МБ"} {
		got, _ := phpbb.Convert(phpbb.Text{Attachments: []phpbb.Attachment{{Name: "a.gpx", Address: "/a", Size: size}}}, resolve)
		if !strings.Contains(got, " · "+want+"<") {
			t.Errorf("%d: %s, want %s", size, got, want)
		}
	}
}
