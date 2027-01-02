package channels

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

// archiveView has the archived topics of one channel, or of all channels that the person can see.
type archiveView struct {
	// channelID is 0 for all channels. The list is the page with the usual topics.
	channelID          int64
	listURL, listTitle string
	topics             []topicRow
	count              int
	canSort            bool
	pages              pages
}

// archiveURL returns the address of the archive of all channels for the ID 0.
func archiveURL(channelID int64) string {
	if channelID == 0 {
		return ui.TopicsPath + "archive/"
	}
	return ui.ChannelURL(channelID) + "archive/"
}

func (h handler) showArchive(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	h.listArchive(w, r, archiveView{listURL: ui.TopicsPath, listTitle: "Обсуждения"}, visible, user.ID)
}

func (h handler) showChannelArchive(w http.ResponseWriter, r *http.Request) {
	if c, ok := h.load(w, r); ok {
		h.listArchive(w, r, archiveView{channelID: c.ID, listURL: ui.ChannelURL(c.ID), listTitle: c.Name}, inChannel, c.ID)
	}
}

// listArchive shows the archived topics that agree with the condition. The argument of the condition is $1.
func (h handler) listArchive(w http.ResponseWriter, r *http.Request, view archiveView, condition string, arg int64) {
	if isSorting(r) {
		h.sortTopics(w, r, topicFilter{channelID: view.channelID, archive: true}, "Архив: "+view.listTitle)
		return
	}
	page, ok := ui.ParsePage(r.URL.Query().Get("page"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	counts, err := countTopics(r.Context(), h.db, condition, arg)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	view.count = counts.Archived
	view.pages = newPages(archiveURL(view.channelID), page, view.count, topicsOnPage)
	if page > view.pages.last {
		http.NotFound(w, r)
		return
	}
	if view.topics, err = selectTopics(r.Context(), h.db, inArchive+" AND "+condition, newestFirst, page, topicsOnPage, arg); err != nil {
		h.fail(w, r, err)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	view.canSort = user.IsAdmin() && len(view.topics) > 0
	templ.Handler(archivePage(view)).ServeHTTP(w, r)
}
