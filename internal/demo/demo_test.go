package demo

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/static"
)

func read(t *testing.T, files fs.FS, name string) string {
	t.Helper()
	data, err := fs.ReadFile(files, name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPageAssets(t *testing.T) {
	names, err := fs.Glob(pages, "*.html")
	if err != nil {
		t.Fatal(err)
	}
	asset := regexp.MustCompile(`(?:src|href)="/static/([^"]+)"`)
	for _, name := range names {
		html := read(t, pages, name)
		for _, match := range asset.FindAllStringSubmatch(html, -1) {
			if _, err := fs.Stat(static.Files, match[1]); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
		if !strings.HasPrefix(name, "topic-") {
			continue
		}
		for _, script := range []string{"compose.js", "home.js", "comments.js"} {
			if !strings.Contains(html, `<script defer src="/static/demo/`+script+`">`) {
				t.Errorf("%s does not load %s", name, script)
			}
		}
	}
}

// Both editors make the address of an old smiley from its name.
func TestSmilies(t *testing.T) {
	list := regexp.MustCompile(`(?s)const smilies = \{(.*?)\};`).FindStringSubmatch(read(t, static.Files, "demo/compose.js"))
	if list == nil {
		t.Fatal("compose.js has no list of smileys")
	}
	names := regexp.MustCompile(`(\w+):'[^']+'`).FindAllStringSubmatch(list[1], -1)
	if len(names) != 11 {
		t.Errorf("found %d smileys, want 11", len(names))
	}
	for _, match := range names {
		if _, err := fs.Stat(static.Files, "demo/smilies/"+match[1]+".gif"); err != nil {
			t.Error(err)
		}
	}
}

// The demo must never give an invented text to a real author of the old forum.
func TestSampleReplies(t *testing.T) {
	home := read(t, static.Files, "demo/home.js")
	people := read(t, static.Files, "demo/people.js")
	sample := regexp.MustCompile(`\{id:'sample-\d+', parent:'(post-\d+)',(?: to:'sample-\d+',)? page:(\d), author:'([^']+)', minutes:\d+(, fresh:true)?`)
	samples := sample.FindAllStringSubmatch(home, -1)
	if len(samples) != 7 {
		t.Fatalf("found %d sample replies, want 7", len(samples))
	}
	var fresh []string
	for _, match := range samples {
		parent, page, author := match[1], match[2], match[3]
		if match[4] != "" {
			fresh = append(fresh, page)
		}
		if !strings.Contains(read(t, pages, "topic-"+page+".html"), `<article id="`+parent+`">`) {
			t.Errorf("page %s has no comment %s", page, parent)
		}
		if !strings.Contains(people, " name:'"+author+"',") {
			t.Errorf("%s is not an invented member", author)
		}
	}
	if want := []string{"1", "3", "5"}; !slices.Equal(fresh, want) {
		t.Errorf("new replies are on pages %v, want %v", fresh, want)
	}
}

// A nickname that the server does not find has a link in the demo, but no page.
func TestNicknames(t *testing.T) {
	lines := strings.Count(read(t, static.Files, "demo/people.js"), "{nickname:")
	if got := len(nicknames()); got == 0 || got != lines {
		t.Errorf("found %d nicknames for %d people", got, lines)
	}
}
