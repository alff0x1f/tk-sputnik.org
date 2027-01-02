// Package channels serves the channels with their topics and the side menu of each person.
package channels

import (
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/go-pkgz/routegroup"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	path        = "/channels/"
	menuTab     = "menu"
	fromList    = "list"
	maxFormSize = 64 << 10
)

type handler struct {
	log *slog.Logger
	db  DB
	// photosDir has the photos of the topics and the comments.
	photosDir string
}

type listView struct {
	// channels are the channels of the open tab.
	channels       []channel
	member, inMenu bool
	search         string
	// all and menu are the counts in the tabs.
	all, menu int
}

// Routes registers the section. The router must load the user, but must not check the origin:
// a guest gets 404 for any request that changes data.
func Routes(router *routegroup.Bundle, log *slog.Logger, db DB, mediaDir string) {
	h := handler{log, db, media.PostsDir(mediaDir)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+path+"{$}", h.list)
	mux.HandleFunc("GET "+path+"{id}/{$}", h.show)
	mux.HandleFunc("GET "+path+"{id}/archive/{$}", h.showChannelArchive)
	mux.HandleFunc("POST "+path+"{id}/menu", h.changeMenu)
	mux.HandleFunc("GET "+ui.ArticlesPath+"{$}", h.listArticles)
	mux.HandleFunc("GET "+ui.TopicsPath+"{$}", h.listDiscussions)
	mux.HandleFunc("GET "+ui.TopicsPath+"archive/{$}", h.showArchive)
	mux.HandleFunc("GET "+ui.TopicsPath+"{id}/{$}", h.showTopic)
	mux.HandleFunc("GET "+newTopicPath, h.showEditor)
	mux.HandleFunc("POST "+newTopicPath, h.addTopic)
	mux.HandleFunc("POST "+newTopicPath+"/preview", h.preview)
	mux.HandleFunc("POST "+ui.TopicActionsPath, h.changeTopics)
	mux.HandleFunc("POST "+ui.TopicsPath+"{id}/comments", h.addComment)
	mux.HandleFunc("POST "+ui.TopicsPath+"{id}/seen", h.saveSeen)
	mux.HandleFunc("GET "+postsPath+"{id}/{$}", h.showPost)
	mux.HandleFunc("GET "+oldPath+"viewtopic.php", h.showOld(true))
	mux.HandleFunc("GET "+oldPath+"viewforum.php", h.showOld(false))

	section := h.guard(http.NewCrossOriginProtection().Handler(mux))
	for _, prefix := range []string{path, ui.ArticlesPath, ui.TopicsPath, postsPath, oldPath} {
		router.Handle(prefix, section)
	}
}

// LoadMenu reads the channels of the side menu. The router must load the user first.
// The page still opens if the database fails.
func LoadMenu(log *slog.Logger, db DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				user, _ := auth.CurrentUser(r.Context())
				menu, err := listMenu(r.Context(), db, user.ID)
				if err != nil {
					log.ErrorContext(r.Context(), "load menu", "error", err)
				} else {
					r = r.WithContext(ui.WithMenu(r.Context(), menu))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (h handler) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.LoadFailed(r.Context()) {
			serverError(w)
			return
		}
		_, member := auth.CurrentUser(r.Context())
		if !member && r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h handler) list(w http.ResponseWriter, r *http.Request) {
	user, member := auth.CurrentUser(r.Context())
	query := r.URL.Query()
	view := listView{member: member, inMenu: member && query.Get("tab") == menuTab, search: cleanSearch(query.Get("q"))}
	found, err := listChannels(r.Context(), h.db, user.ID, view.search)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	view.all = len(found)
	for _, c := range found {
		if c.InMenu {
			view.menu++
		}
		if c.InMenu || !view.inMenu {
			view.channels = append(view.channels, c)
		}
	}
	templ.Handler(listPage(view)).ServeHTTP(w, r)
}

func (h handler) changeMenu(w http.ResponseWriter, r *http.Request) {
	c, ok := h.load(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не удалось прочитать форму.", http.StatusBadRequest)
		return
	}
	inMenu, ok := ui.ReadMenuSwitch(r.PostForm)
	if !ok {
		http.Error(w, "Не удалось прочитать форму.", http.StatusBadRequest)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	if err := chooseMenu(r.Context(), h.db, user.ID, c.ID, inMenu); err != nil {
		h.fail(w, r, err)
		return
	}
	next := ui.ChannelURL(c.ID)
	if r.PostForm.Get("from") == fromList {
		next = listURL(r.PostForm.Get("tab") == menuTab, cleanSearch(r.PostForm.Get("q")))
	}
	http.Redirect(w, r, next, http.StatusSeeOther) //nolint:gosec // next is always a page of this section
}

// load answers the request itself and returns false if the person cannot see the channel.
func (h handler) load(w http.ResponseWriter, r *http.Request) (channel, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return channel{}, false
	}
	user, _ := auth.CurrentUser(r.Context())
	c, err := findChannel(r.Context(), h.db, user.ID, id)
	if err != nil {
		h.failFind(w, r, "channel", err)
		return channel{}, false
	}
	return c, true
}

func (h handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "channels failed", "error", err)
	serverError(w)
}

func serverError(w http.ResponseWriter) {
	http.Error(w, "Ошибка сервера. Попробуйте позже.", http.StatusInternalServerError)
}

func cleanSearch(value string) string { return strings.TrimSpace(db.CleanText(value)) }

func menuURL(id int64) string { return ui.ChannelURL(id) + "menu" }

func listURL(inMenu bool, search string) string {
	query := url.Values{}
	if inMenu {
		query.Set("tab", menuTab)
	}
	if search != "" {
		query.Set("q", search)
	}
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

func (v listView) emptyMessage() string {
	switch {
	case v.search != "":
		return "Каналы не найдены."
	case v.all > 0:
		return "Выберите каналы на вкладке «Все», чтобы добавить их в меню."
	}
	return "Каналов пока нет."
}
