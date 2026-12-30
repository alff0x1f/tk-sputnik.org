package wordpress

import (
	_ "embed" // the mapping files
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Kinds of the posts in the mapping. A skipped post does not come to the site.
const (
	kindArticle    = "article"
	kindDiscussion = "discussion"
	kindSkip       = "skip"
)

// checkNickname marks an author who has only the same nickname on the forum. A person must confirm it.
const checkNickname = "nickname"

//go:embed articles.tsv
var articlesFile string

//go:embed authors.tsv
var authorsFile string

// Mapping has the decisions of a person about the posts and their authors.
type Mapping struct {
	// Posts and Authors have the WordPress IDs as keys.
	Posts   map[int64]MappedPost
	Authors map[int64]MappedAuthor
}

type MappedPost struct {
	// Forum is the ID of the old forum that gives the channel.
	Forum int64
	Kind  string
	// Topics are the IDs of the forum topics about the same subject.
	Topics []int64
}

type MappedAuthor struct {
	// User is the ID of a user of the old forum, or 0 for a new user.
	User  int64
	Check string
}

// ReadMapping reads the files that are in the binary.
func ReadMapping() (Mapping, error) { return parseMapping(articlesFile, authorsFile) }

func parseMapping(articles, authors string) (Mapping, error) {
	m := Mapping{map[int64]MappedPost{}, map[int64]MappedAuthor{}}
	err := readTable(articles, []string{"id", "date", "title", "channel", "kind", "topics"}, func(id int64, row []string) error {
		if m.Posts[id].Kind != "" {
			return errRepeated
		}
		post := MappedPost{Kind: row[4]}
		if !slices.Contains([]string{kindArticle, kindDiscussion, kindSkip}, post.Kind) {
			return fmt.Errorf("неизвестный вид «%s»", post.Kind)
		}
		var err error
		if post.Forum, err = parseID(row[3]); err != nil {
			return fmt.Errorf("канал: %w", err)
		}
		if row[5] != "" {
			for value := range strings.SplitSeq(row[5], ",") {
				topic, err := parseID(value)
				if err != nil {
					return fmt.Errorf("тема форума: %w", err)
				}
				post.Topics = append(post.Topics, topic)
			}
		}
		m.Posts[id] = post
		return nil
	})
	if err != nil {
		return m, fmt.Errorf("articles.tsv: %w", err)
	}
	err = readTable(authors, []string{"id", "name", "user", "check"}, func(id int64, row []string) error {
		if _, ok := m.Authors[id]; ok {
			return errRepeated
		}
		author := MappedAuthor{Check: row[3]}
		if author.Check != "" && author.Check != checkNickname {
			return fmt.Errorf("неизвестная пометка «%s»", author.Check)
		}
		if row[2] != "" {
			var err error
			if author.User, err = parseID(row[2]); err != nil {
				return fmt.Errorf("пользователь форума: %w", err)
			}
		}
		m.Authors[id] = author
		return nil
	})
	if err != nil {
		return m, fmt.Errorf("authors.tsv: %w", err)
	}
	return m, nil
}

var errRepeated = errors.New("ID повторяется")

// readTable gives the rows without the header. The first column is always an ID.
func readTable(source string, columns []string, read func(id int64, row []string) error) error {
	header, rest, _ := strings.Cut(source, "\n")
	if header != strings.Join(columns, "\t") {
		return fmt.Errorf("нужны колонки: %s", strings.Join(columns, ", "))
	}
	number := 1
	for line := range strings.Lines(rest) {
		number++
		row := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		if len(row) != len(columns) {
			return fmt.Errorf("строка %d: колонок %d, нужно %d", number, len(row), len(columns))
		}
		id, err := parseID(row[0])
		if err == nil {
			err = read(id, row)
		}
		if err != nil {
			return fmt.Errorf("строка %d: %w", number, err)
		}
	}
	return nil
}

func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("неверный ID «%s»", value)
	}
	return id, nil
}
