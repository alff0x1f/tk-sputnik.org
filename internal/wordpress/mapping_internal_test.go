package wordpress

import (
	"slices"
	"strings"
	"testing"
)

func TestMappingFiles(t *testing.T) {
	t.Parallel()
	m, err := ReadMapping()
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Posts) != 460 || len(m.Authors) != 19 {
		t.Errorf("%d posts and %d authors, want 460 and 19", len(m.Posts), len(m.Authors))
	}
	// The IDs of the forums that are channels of the site.
	forums := []int64{2, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 25, 26, 27, 28, 29, 30, 32, 33, 34, 35}
	for id, post := range m.Posts {
		if !slices.Contains(forums, post.Forum) {
			t.Errorf("post %d: unknown forum %d", id, post.Forum)
		}
	}
	if strings.Contains(authorsFile, "@") {
		t.Error("the file of the authors has an email")
	}
}

func TestParseMapping(t *testing.T) {
	t.Parallel()
	const articles, authors = "id\tdate\ttitle\tchannel\tkind\ttopics\n", "id\tname\tuser\tcheck\n"
	m, err := parseMapping(articles+"5\t2010-01-01\tПоход\t11\tarticle\t7,8\n6\t2010-01-01\tВидео\t18\tskip\t\n", authors+"1\tАнна\t4\tnickname\n2\tБорис\t\t\n")
	if err != nil {
		t.Fatal(err)
	}
	if p := m.Posts[5]; p.Forum != 11 || p.Kind != kindArticle || !slices.Equal(p.Topics, []int64{7, 8}) || m.Posts[6].Topics != nil {
		t.Errorf("posts %v", m.Posts)
	}
	if m.Authors[1] != (MappedAuthor{4, checkNickname}) || m.Authors[2] != (MappedAuthor{}) {
		t.Errorf("authors %v", m.Authors)
	}
	for _, tt := range []struct{ name, articles, authors, want string }{
		{"missing column in the header", "id\tdate\ttitle\tchannel\tkind\n", authors, "нужны колонки"},
		{"missing column in a row", articles + "5\t2010-01-01\tПоход\t11\tarticle\n", authors, "строка 2: колонок 5"},
		{"unknown kind", articles + "5\t2010-01-01\tПоход\t11\tnews\t\n", authors, "неизвестный вид «news»"},
		{"repeated post", articles + "5\t\tА\t11\tskip\t\n5\t\tБ\t11\tskip\t\n", authors, "строка 3: ID повторяется"},
		{"no channel", articles + "5\t\tА\t\tskip\t\n", authors, "канал"},
		{"bad topic", articles + "5\t\tА\t11\tskip\t7,x\n", authors, "неверный ID «x»"},
		{"missing column of the authors", articles, "id\tname\tuser\n", "authors.tsv: нужны колонки"},
		{"repeated author", articles, authors + "1\tА\t\t\n1\tА\t\t\n", "ID повторяется"},
		{"unknown mark", articles, authors + "1\tА\t\tyes\n", "неизвестная пометка"},
	} {
		if _, err := parseMapping(tt.articles, tt.authors); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error %v, want %q", tt.name, err, tt.want)
		}
	}
}
