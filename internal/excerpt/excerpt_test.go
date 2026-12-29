package excerpt_test

import (
	"strings"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/excerpt"
)

func TestFromHTML(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct{ source, want string }{
		"empty":             {"", ""},
		"inline tags":       {"По<b>ехали</b> <i>завтра</i>", "Поехали завтра"},
		"lines":             {" Раз<br><br>два \n\t три<ul><li>четыре</li><li>пять</li></ul>", "Раз два три четыре пять"},
		"entities":          {"Соль &amp; спички &lt;b&gt;", "Соль & спички <b>"},
		"quote":             {"<blockquote><cite>Анна</cite>Чужое</blockquote>Своё", "Своё"},
		"quote in a quote":  {"До<blockquote>Раз<blockquote>Два</blockquote>Три</blockquote>после", "До после"},
		"spoiler":           {"<details><summary>Спойлер</summary>Тайна</details>Ответ", "Ответ"},
		"smiley":            {`Да<img src="/a.gif" alt=":)">нет`, "Да нет"},
		"only a smiley":     {`<img src="/a.gif" alt=":)">`, ""},
		"only a quote":      {"<blockquote>Чужое</blockquote><br>", ""},
		"attachment":        {`Трек<div class="post-attachment">Вложение: a.gpx</div>`, "Трек Вложение: a.gpx"},
		"longest full text": {strings.Repeat("я", 200), strings.Repeat("я", 200)},
		"long text":         {strings.Repeat("я", 201), strings.Repeat("я", 199) + "…"},
		"cut at a space":    {strings.Repeat("я", 198) + " конец", strings.Repeat("я", 198) + "…"},
	} {
		if got := excerpt.FromHTML(tt.source); got != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}
