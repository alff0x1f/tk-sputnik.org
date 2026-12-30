package channels

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	topicsPath   = "/topics/"
	postsPath    = "/posts/"
	topicsOnPage = 25
	// commentsOnPage does not include the leader, which is on every page.
	commentsOnPage = 20
)

type channelView struct {
	channel
	member bool
	topics []topicRow
	// count is the number of topics on all pages.
	count int
	pages pages
}

type topicView struct {
	topic
	leader   post
	comments []comment
	pages    pages
	// connected are the articles of a forum topic, or the forum topics of an article.
	connected []connectedTopic
}

// comment has its number in the topic. The leader is not in the count.
type comment struct {
	post
	Number int
}

// pages are the page numbers of a list. The address is the first page of the list, and it can have a query.
type pages struct {
	address       string
	current, last int
}

func newPages(address string, current, count, size int) pages {
	return pages{address, current, max(1, (count+size-1)/size)}
}

func (p pages) url(page int) string {
	if page == 1 {
		return p.address
	}
	separator := "?"
	if strings.Contains(p.address, "?") {
		separator = "&"
	}
	return p.address + separator + "page=" + strconv.Itoa(page)
}

// numbers returns the first two pages, the last two, and two on each side of the open page. A zero is a gap.
func (p pages) numbers() []int {
	var numbers []int
	for page := 1; page <= p.last; page++ {
		if page <= 2 || page > p.last-2 || page >= p.current-2 && page <= p.current+2 {
			numbers = append(numbers, page)
		} else if numbers[len(numbers)-1] != 0 {
			numbers = append(numbers, 0)
		}
	}
	return numbers
}

// oldYear returns the year of the topic if its last post is from a later year. Without it, a new comment makes an old
// topic look new.
func (t topicRow) oldYear() string {
	year := t.CreatedAt.In(clubtime.Zone).Year()
	if year >= t.LastAt.In(clubtime.Zone).Year() {
		return ""
	}
	return strconv.Itoa(year)
}

func topicURL(id int64) string { return topicsPath + strconv.FormatInt(id, 10) + "/" }

func postURL(id int64) string { return postsPath + strconv.FormatInt(id, 10) + "/" }

func postAnchor(id int64) string { return "post-" + strconv.FormatInt(id, 10) }

// postPageURL returns the address of the post in its topic. The position of the leader is 0.
func postPageURL(topicID, postID int64, position int) string {
	list := pages{address: topicURL(topicID)}
	return list.url(max(1, (position+commentsOnPage-1)/commentsOnPage)) + "#" + postAnchor(postID)
}

func (h handler) show(w http.ResponseWriter, r *http.Request) {
	c, ok := h.load(w, r)
	if !ok {
		return
	}
	page, ok := ui.ParsePage(r.URL.Query().Get("page"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	count, err := countTopics(r.Context(), h.db, c.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	view := channelView{channel: c, count: count, pages: newPages(ui.ChannelURL(c.ID), page, count, topicsOnPage)}
	if page > view.pages.last {
		http.NotFound(w, r)
		return
	}
	if view.topics, err = listTopics(r.Context(), h.db, c.ID, page); err != nil {
		h.fail(w, r, err)
		return
	}
	_, view.member = auth.CurrentUser(r.Context())
	templ.Handler(channelPage(view)).ServeHTTP(w, r)
}

func (h handler) showTopic(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	page, ok := ui.ParsePage(r.URL.Query().Get("page"))
	if err != nil || !ok {
		http.NotFound(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	t, err := findTopic(r.Context(), h.db, user.ID, id)
	if err != nil {
		h.failFind(w, r, "topic", err)
		return
	}
	view := topicView{topic: t, pages: newPages(topicURL(id), page, t.Comments, commentsOnPage)}
	if page > view.pages.last {
		http.NotFound(w, r)
		return
	}
	first := (page-1)*commentsOnPage + 1
	posts, err := listPosts(r.Context(), h.db, id, first)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if view.connected, err = listConnected(r.Context(), h.db, user.ID, id); err != nil {
		h.fail(w, r, err)
		return
	}
	view.leader = posts[0]
	for i, p := range posts[1:] {
		view.comments = append(view.comments, comment{p, first + i})
	}
	templ.Handler(topicPage(view)).ServeHTTP(w, r)
}

func (h handler) showPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	topicID, position, err := findPost(r.Context(), h.db, user.ID, id)
	if err != nil {
		h.failFind(w, r, "post", err)
		return
	}
	http.Redirect(w, r, postPageURL(topicID, id, position), http.StatusFound)
}

func (h handler) failFind(w http.ResponseWriter, r *http.Request, name string, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	h.fail(w, r, fmt.Errorf("find %s: %w", name, err))
}

// plural selects the Russian form of a noun, for example «комментарий», «комментария», «комментариев».
func plural(n int, one, few, many string) string {
	switch {
	case slices.Contains([]int{11, 12, 13, 14}, n%100):
		return many
	case n%10 == 1:
		return one
	case n%10 >= 2 && n%10 <= 4:
		return few
	}
	return many
}
