package wordpress

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"strings"
)

type counts struct{ added, updated, unchanged int64 }

type problem struct {
	kind string
	id   int64
	text string
}

// Report has only the IDs of the old club site and the addresses from its texts.
type Report struct {
	authors, topics, posts, comments counts
	skippedPosts, lostComments       []int64
	withoutCover                     []int64
	lostImages, lostLinks, codes     []problem
}

func (r *Report) add(kind string, id int64, p Problems) {
	for _, part := range []struct {
		list  *[]problem
		texts []string
	}{{&r.lostImages, p.Images}, {&r.lostLinks, p.Links}, {&r.codes, p.Codes}} {
		for _, text := range part.texts {
			*part.list = append(*part.list, problem{kind, id, text})
		}
	}
}

// Write prints the report. All IDs are the IDs of the old club site.
func (r *Report) Write(w io.Writer) error {
	b := bufio.NewWriter(w)
	line := func(format string, args ...any) { _, _ = fmt.Fprintf(b, format+"\n", args...) }
	for _, part := range []struct {
		name string
		counts
	}{{"Новые авторы", r.authors}, {"Темы", r.topics}, {"Тексты записей", r.posts}, {"Комментарии", r.comments}} {
		line("%s: новых %d, обновлено %d, без изменений %d", part.name, part.added, part.updated, part.unchanged)
	}
	for _, part := range []struct {
		title string
		ids   []int64
	}{
		{"Пропущенные записи (skip в articles.tsv)", r.skippedPosts},
		{"Пропущенные комментарии, у которых нет опубликованной записи", r.lostComments},
		{"Статьи без обложки", r.withoutCover},
	} {
		if len(part.ids) > 0 {
			ids := slices.Sorted(slices.Values(part.ids))
			line("\n%s: %d\n  %s", part.title, len(ids), strings.Trim(strings.ReplaceAll(fmt.Sprint(ids), " ", ", "), "[]"))
		}
	}
	for _, part := range []struct {
		title string
		list  []problem
	}{{"Изображения без файла", r.lostImages}, {"Внутренние ссылки без цели", r.lostLinks}, {"Неизвестные шорткоды", r.codes}} {
		if len(part.list) == 0 {
			continue
		}
		line("\n%s: %d", part.title, len(part.list))
		for _, item := range part.list {
			line("  %s %d: %s", item.kind, item.id, item.text)
		}
	}
	return b.Flush()
}
