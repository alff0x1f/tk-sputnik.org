package channels

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/excerpt"
	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
)

const (
	commentLimit       = 5000
	commentPhotosLimit = 10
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

// errOtherUser is for a page that was open when a different member logged in on the same computer.
var errOtherUser = problem{http.StatusConflict, "Вы вошли под другим именем. Обновите страницу."}

func invalid(format string, args ...any) error {
	return problem{http.StatusUnprocessableEntity, fmt.Sprintf(format, args...)}
}

func (h handler) addComment(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	defer removeTemporaryFiles(r)
	p, err := readComment(w, r, user)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	id, err := createComment(r.Context(), h.db, h.photosDir, p)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	position, err := readPosition(r.Context(), h.db, id)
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
	if extra := utf8.RuneCountInString(p.source) - commentLimit; extra > 0 {
		return newPost{}, invalid("Комментарий слишком длинный. Лишних знаков: %d.", extra)
	}
	p.html = markdown.Comment(p.source)
	if p.photos, err = readPhotos(r, commentPhotosLimit, media.Thumbnail); err != nil {
		return newPost{}, err
	}
	if len(p.photos) > 0 {
		// The text can have only invisible characters.
		if markdown.IsBlank(p.html) {
			p.source, p.html = "", ""
		}
		p.html += commentPhotos(p.photos)
	}
	if markdown.IsBlank(p.html) {
		return newPost{}, invalid("Напишите текст комментария или добавьте фото.")
	}
	p.excerpt = excerptOf(p)
	return p, nil
}

func excerptOf(p newPost) string {
	text := excerpt.FromHTML(p.html)
	if text == "" && len(p.photos) > 0 {
		return "Фото"
	}
	return text
}

// readMessage reads the form and checks the fields that each message has.
func readMessage(w http.ResponseWriter, r *http.Request, user auth.User) error {
	if err := readForm(w, r); err != nil {
		return err
	}
	if r.PostForm.Get("user") != strconv.FormatInt(user.ID, 10) {
		return errOtherUser
	}
	if !sendKey.MatchString(r.PostForm.Get("key")) {
		return problem{http.StatusBadRequest, "Сообщение пришло с ошибкой. Обновите страницу и отправьте его ещё раз."}
	}
	return nil
}

func readForm(w http.ResponseWriter, r *http.Request) error {
	limit := int64(maxTextRequest)
	// The address tells about the photos, because the time and the size are necessary before the form.
	if r.URL.Query().Has("photos") {
		limit = maxPhotosRequest
		if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(photosReadTime)); err != nil {
			return fmt.Errorf("give time for photos: %w", err)
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	err := r.ParseMultipartForm(maxTextRequest) //nolint:gosec // the line above limits the body
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return problem{http.StatusRequestEntityTooLarge, "Сообщение слишком большое."}
	}
	if err != nil {
		return problem{http.StatusBadRequest, "Сообщение пришло с ошибкой. Отправьте его ещё раз."}
	}
	return nil
}

// removeTemporaryFiles is necessary after readForm. The server removes the files only for its own request, and the handlers
// get a copy of it from the middleware.
func removeTemporaryFiles(r *http.Request) {
	if r.MultipartForm != nil {
		_ = r.MultipartForm.RemoveAll()
	}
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

func (h handler) failMessage(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errClosed) {
		err = problem{http.StatusConflict, "Тема закрыта, новые комментарии в ней не принимаются."}
	} else if errors.Is(err, errArchived) {
		err = problem{http.StatusConflict, "Тема в архиве, новые комментарии в ней не принимаются."}
	} else if errors.Is(err, errDeleted) {
		err = problem{http.StatusConflict, "Тема удалена, новые комментарии в ней не принимаются."}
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
