package phpbb

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Reasons to skip a record.
const (
	skipMoved      = "перенесена в другой форум, старый адрес ведёт на новую тему"
	skipEmpty      = "нет постов"
	skipUnapproved = "не проверено модератором"
	skipLostTopic  = "пропущена его тема"
)

type record struct {
	id   int64
	text string
}

type counts struct{ added, updated, unchanged int64 }

// account is an account of this site that changed its ID.
type account struct {
	name     string
	from, to int64
}

// Report has titles from closed forums, so it must not be public. It never has an email.
type Report struct {
	users, avatars              counts
	channels, topics, posts     counts
	skippedTopics, skippedPosts map[string][]int64
	connectedUsers, movedUsers  []account
	usedChannels, movedChannels []account
	unknownTags, lostLinks      []record
	lostFiles, lostPictures     []record
	polls                       []record
	lostMoves, lostAvatars      []int64
}

func newReport() *Report {
	return &Report{skippedTopics: map[string][]int64{}, skippedPosts: map[string][]int64{}}
}

func (r *Report) skipTopic(reason string, id int64) {
	r.skippedTopics[reason] = append(r.skippedTopics[reason], id)
}

func (r *Report) skipPost(reason string, id int64) {
	r.skippedPosts[reason] = append(r.skippedPosts[reason], id)
}

// Write prints the report. All IDs of the problems are the IDs of the old forum.
func (r *Report) Write(w io.Writer) error {
	b := bufio.NewWriter(w)
	line := func(format string, args ...any) { _, _ = fmt.Fprintf(b, format+"\n", args...) }

	for _, part := range []struct {
		name string
		counts
	}{{"Пользователи", r.users}, {"Аватарки", r.avatars}, {"Каналы", r.channels}, {"Темы", r.topics}, {"Посты", r.posts}} {
		line("%s: новых %d, обновлено %d, без изменений %d", part.name, part.added, part.updated, part.unchanged)
	}
	for _, part := range []struct {
		name    string
		reasons map[string][]int64
	}{{"темы", r.skippedTopics}, {"посты", r.skippedPosts}} {
		for _, reason := range []string{skipMoved, skipEmpty, skipUnapproved, skipLostTopic} {
			if ids := slices.Sorted(slices.Values(part.reasons[reason])); len(ids) > 0 {
				line("\nПропущены %s (%s): %d\n  %s", part.name, reason, len(ids), joinIDs(ids))
			}
		}
	}
	accounts := func(title string, list []account) {
		if len(list) == 0 {
			return
		}
		line("\n%s: %d", title, len(list))
		for _, a := range list {
			line("  %s: %d → %d", a.name, a.from, a.to)
		}
	}
	accounts("Аккаунты сайта, которые стали старыми авторами", r.connectedUsers)
	accounts("Аккаунты сайта, которые получили другой ID", r.movedUsers)
	accounts("Форумы, которые используют канал сайта", r.usedChannels)
	accounts("Каналы сайта, которые получили другой ID", r.movedChannels)

	records := func(title, name string, list []record) {
		if len(list) == 0 {
			return
		}
		slices.SortFunc(list, func(a, b record) int { return cmp.Or(cmp.Compare(a.id, b.id), cmp.Compare(a.text, b.text)) })
		line("\n%s: %d", title, len(list))
		for _, item := range list {
			line("  %s %d: %s", name, item.id, item.text)
		}
	}
	records("Неизвестные теги", "пост", r.unknownTags)
	records("Внутренние ссылки без цели", "пост", r.lostLinks)
	records("Вложения без файла", "пост", r.lostFiles)
	records("Картинки с других сайтов без файла", "пост", r.lostPictures)
	records("Темы с опросами", "тема", r.polls)
	if len(r.lostMoves) > 0 {
		line("\nПеренесённые темы без новой темы: %s", joinIDs(slices.Sorted(slices.Values(r.lostMoves))))
	}
	if len(r.lostAvatars) > 0 {
		line("\nПользователи, у которых файл аватарки потерян или повреждён: %d\n  %s", len(r.lostAvatars), joinIDs(r.lostAvatars))
	}
	return b.Flush()
}

func joinIDs(ids []int64) string {
	return strings.Trim(strings.ReplaceAll(fmt.Sprint(ids), " ", ", "), "[]")
}
