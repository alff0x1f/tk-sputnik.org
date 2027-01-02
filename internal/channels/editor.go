package channels

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/a-h/templ"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/markdown"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	newTopicPath     = ui.TopicsPath + "new"
	titleLimit       = 120
	topicLimit       = 50000
	topicPhotosLimit = 50
)

type editorView struct {
	// user is empty for a guest, who sees only the login button.
	user     auth.User
	channels []channel
	// channelID is 0 if the person did not come from a channel.
	channelID int64
}

// newTopicURL returns the address of the editor. The channelID is 0 for no channel.
func newTopicURL(channelID int64) string {
	if channelID == 0 {
		return newTopicPath
	}
	return newTopicPath + "?channel=" + strconv.FormatInt(channelID, 10)
}

func (h handler) showEditor(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	view := editorView{user: user}
	if value := r.URL.Query().Get("channel"); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if _, err := findChannel(r.Context(), h.db, user.ID, id); err != nil {
			h.failFind(w, r, "channel", err)
			return
		}
		view.channelID = id
	}
	if user.ID != 0 {
		var err error
		if view.channels, err = listChannels(r.Context(), h.db, user.ID, ""); err != nil {
			h.fail(w, r, err)
			return
		}
	}
	templ.Handler(editorPage(view)).ServeHTTP(w, r)
}

func (h handler) addTopic(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	defer removeTemporaryFiles(r)
	if err := readMessage(w, r, user); err != nil {
		h.failMessage(w, r, err)
		return
	}
	channelID, title, p, err := readTopic(r, user)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	id, err := createTopic(r.Context(), h.db, h.photosDir, channelID, title, p)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	w.Header().Set("Location", topicURL(id))
	w.WriteHeader(http.StatusCreated)
}

func readTopic(r *http.Request, user auth.User) (channelID int64, title string, p newPost, err error) {
	channelID, err = strconv.ParseInt(r.PostForm.Get("channel"), 10, 64)
	if err != nil {
		return 0, "", p, invalid("Выберите канал для темы.")
	}
	title = strings.Join(strings.Fields(db.CleanText(r.PostForm.Get("title"))), " ")
	if markdown.IsBlank(templ.EscapeString(title)) {
		return 0, "", p, invalid("Напишите заголовок.")
	}
	if extra := utf8.RuneCountInString(title) - titleLimit; extra > 0 {
		return 0, "", p, invalid("Заголовок слишком длинный. Лишних знаков: %d.", extra)
	}
	p = newPost{authorID: user.ID, sendKey: r.PostForm.Get("key"), source: cleanMessage(r.PostForm.Get("text"))}
	if extra := utf8.RuneCountInString(p.source) - topicLimit; extra > 0 {
		return 0, "", p, invalid("Текст слишком длинный. Лишних знаков: %d.", extra)
	}
	photos, err := readPhotos(r, topicPhotosLimit, media.Medium)
	if err != nil {
		return 0, "", p, err
	}
	sent := map[string]photo{}
	for _, one := range photos {
		sent[one.id] = one
	}
	for _, id := range markdown.Photos(p.source) {
		one, ok := sent[id]
		if !ok {
			return 0, "", p, invalid("Часть фото не пришла. Уберите их из текста и добавьте снова.")
		}
		p.photos = append(p.photos, one)
	}
	p.html = markdown.Topic(p.source, func(id string) string { return sent[id].html() })
	if markdown.IsBlank(p.html) {
		return 0, "", p, invalid("Напишите текст темы или добавьте фото.")
	}
	p.excerpt = excerptOf(p)
	return channelID, title, p, nil
}

// preview shows Markdown as HTML for the editor. The text can be over the limit, because a person must be able to shorten it.
func (h handler) preview(w http.ResponseWriter, r *http.Request) {
	defer removeTemporaryFiles(r)
	if err := readForm(w, r); err != nil {
		h.failMessage(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(markdown.Topic(cleanMessage(r.PostForm.Get("text")), markdown.EditorPhoto))) //nolint:gosec // the package makes safe HTML
}
