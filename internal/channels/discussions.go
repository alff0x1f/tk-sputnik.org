package channels

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const filterUnanswered = "unanswered"

// discussionsView has the topics of all channels, articles included.
type discussionsView struct {
	unanswered bool
	canSort    bool
	counts     topicCounts
	topics     []topicRow
	pages      pages
}

// count is the number of topics on all pages of the open tab.
func (v discussionsView) count() int {
	if v.unanswered {
		return v.counts.Unanswered
	}
	return v.counts.All
}

func discussionsURL(unanswered bool) string {
	if unanswered {
		return ui.TopicsPath + "?filter=" + filterUnanswered
	}
	return ui.TopicsPath
}

func discussionsName(unanswered bool) string {
	if unanswered {
		return "Без ответов"
	}
	return "Все темы"
}

func (h handler) listDiscussions(w http.ResponseWriter, r *http.Request) {
	if isSorting(r) {
		h.sortTopics(w, r, topicFilter{}, "Обсуждения")
		return
	}
	// URL.Query drops a damaged parameter, so the page would show topics that the address does not ask for.
	query, err := url.ParseQuery(r.URL.RawQuery)
	filter := query.Get("filter")
	page, ok := ui.ParsePage(query.Get("page"))
	if err != nil || !ok || filter != "" && filter != filterUnanswered {
		http.NotFound(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	view := discussionsView{unanswered: filter == filterUnanswered}
	if view.counts, err = countTopics(r.Context(), h.db, visible, user.ID); err != nil {
		h.fail(w, r, err)
		return
	}
	view.pages = newPages(discussionsURL(view.unanswered), page, view.count(), topicsOnPage)
	if page > view.pages.last {
		http.NotFound(w, r)
		return
	}
	condition := inLists + " AND " + visible
	if view.unanswered {
		condition += " AND " + hasOnePost
	}
	// Pinned topics have no special place here.
	if view.topics, err = selectTopics(r.Context(), h.db, condition, newestFirst, page, topicsOnPage, user.ID); err != nil {
		h.fail(w, r, err)
		return
	}
	view.canSort = user.IsAdmin() && len(view.topics) > 0
	templ.Handler(discussionsPage(view)).ServeHTTP(w, r)
}
