package channels

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/excerpt"
	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
)

const (
	commentLimit = 5000
	// maxTextRequest is enough for the longest text, because a character takes up to 4 bytes.
	maxTextRequest = 1 << 20
)

var (
	sendKey    = regexp.MustCompile(`^[0-9a-zA-Z-]{8,64}$`)
	lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")
)

// problem is a mistake in a message. The browser shows its text to the person.
type problem struct {
	status int
	text   string
}

func (p problem) Error() string { return p.text }

func invalid(format string, args ...any) error {
	return problem{http.StatusUnprocessableEntity, fmt.Sprintf(format, args...)}
}

func (h handler) addComment(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	p, err := readComment(w, r, user)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	id, err := createComment(r.Context(), h.db, p)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	_, position, err := findPost(r.Context(), h.db, user.ID, id)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	saved, err := readPost(r.Context(), h.db, p.topicID, id)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	w.Header().Set("Location", postPageURL(p.topicID, id, position))
	templ.Handler(comment(saved, true), templ.WithStatus(http.StatusCreated)).ServeHTTP(w, r)
}

func readComment(w http.ResponseWriter, r *http.Request, user auth.User) (newPost, error) {
	topicID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return newPost{}, pgx.ErrNoRows
	}
	if err := readMessage(w, r, user); err != nil {
		return newPost{}, err
	}
	p := newPost{authorID: user.ID, topicID: topicID, sendKey: r.PostForm.Get("key"), source: cleanMessage(r.PostForm.Get("text"))}
	if p.parentID, err = readID(r, "parent"); err != nil {
		return newPost{}, err
	}
	if p.answeredReply, err = readID(r, "reply_to"); err != nil {
		return newPost{}, err
	}
	if isBlank(p.source) {
		return newPost{}, invalid("Напишите текст комментария.")
	}
	if extra := utf8.RuneCountInString(p.source) - commentLimit; extra > 0 {
		return newPost{}, invalid("Комментарий слишком длинный. Лишних знаков: %d.", extra)
	}
	p.html = markdown.Comment(p.source)
	p.excerpt = excerpt.FromHTML(p.html)
	return p, nil
}

// readMessage reads the form and checks the fields that each message has.
func readMessage(w http.ResponseWriter, r *http.Request, user auth.User) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxTextRequest)
	if err := r.ParseMultipartForm(maxTextRequest); err != nil { //nolint:gosec // the line above limits the body
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			return problem{http.StatusRequestEntityTooLarge, "Сообщение слишком большое."}
		}
		return problem{http.StatusBadRequest, "Сообщение пришло с ошибкой. Отправьте его ещё раз."}
	}
	// A page can stay open after a different member logs in on the same computer.
	if r.PostForm.Get("user") != strconv.FormatInt(user.ID, 10) {
		return problem{http.StatusConflict, "Вы вошли под другим именем. Обновите страницу."}
	}
	if !sendKey.MatchString(r.PostForm.Get("key")) {
		return problem{http.StatusBadRequest, "Сообщение пришло с ошибкой. Обновите страницу и отправьте его ещё раз."}
	}
	return nil
}

func readID(r *http.Request, name string) (*int64, error) {
	value := r.PostForm.Get(name)
	if value == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, errWrongParent
	}
	return &id, nil
}

func cleanMessage(text string) string {
	return strings.TrimSpace(lineBreaks.Replace(db.CleanText(text)))
}

// isBlank is true also for a text that has only invisible characters.
func isBlank(text string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool { return !unicode.IsSpace(r) && !unicode.In(r, unicode.C) })
}

func (h handler) failMessage(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errClosed) {
		err = problem{http.StatusConflict, "Тема закрыта, новые комментарии в ней не принимаются."}
	} else if errors.Is(err, errWrongParent) {
		err = invalid("Комментарий, на который вы отвечаете, не найден. Обновите страницу.")
	} else if errors.Is(err, errUsedKey) {
		err = invalid("Это сообщение уже отправлено. Обновите страницу.")
	}
	if p, ok := errors.AsType[problem](err); ok {
		http.Error(w, p.text, p.status)
		return
	}
	h.failFind(w, r, "message", err)
}
