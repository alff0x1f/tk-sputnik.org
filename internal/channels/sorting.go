package channels

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	// A list with the parameter «mode» is the mode «Выбрать темы», in which admins change many topics at once.
	modeParam    = "mode"
	modeSort     = "sort"
	topicsInSort = 100
	// scopeList in an action means all topics of a list. See scope.
	scopeList = "list"

	anyReplies  = ""
	noReplies   = "0"
	fewReplies  = "1"
	hasFewPosts = "(SELECT count(*) FROM posts WHERE topic_id = t.id) <= 2"
)

// topicFilter selects the topics of one list for the mode «Выбрать темы».
type topicFilter struct {
	// channelID is 0 for all channels.
	channelID int64
	archive   bool
	// year is the last permitted year of the last post, or 0 for any year.
	year    int
	replies string
}

// yearCount is a choice in the filter. The count includes the topics of the years before.
type yearCount struct {
	year, count int
}

type sortView struct {
	filter topicFilter
	title  string
	topics []topicRow
	// count is the number of topics on all pages.
	count int
	years []yearCount
	pages pages
	// targets are the channels for a move. In a list of all channels, each channel is possible.
	targets []moveTarget
}

func isSorting(r *http.Request) bool { return r.URL.Query().Has(modeParam) }

func discussionsFilter(unanswered bool) topicFilter {
	if unanswered {
		return topicFilter{replies: noReplies}
	}
	return topicFilter{}
}

// read takes the year and the replies from the values.
func (f topicFilter) read(values url.Values) (topicFilter, bool) {
	f.replies = values.Get("replies")
	if !slices.Contains([]string{anyReplies, noReplies, fewReplies}, f.replies) {
		return f, false
	}
	if value := values.Get("year"); value != "" {
		f.year, _ = strconv.Atoi(value)
		return f, yearFormat.MatchString(value) && f.year > 0
	}
	return f, true
}

func (f topicFilter) listURL() string {
	switch {
	case f.archive:
		return archiveURL(f.channelID)
	case f.channelID == 0:
		return ui.TopicsPath
	}
	return ui.ChannelURL(f.channelID)
}

func (f topicFilter) url() string {
	address := f.listURL() + "?" + modeParam + "=" + modeSort
	if f.year != 0 {
		address += "&year=" + strconv.Itoa(f.year)
	}
	if f.replies != anyReplies {
		address += "&replies=" + f.replies
	}
	return address
}

// scope has the fields of an action for all topics that agree with the filter. The count is the number on the page.
func (f topicFilter) scope(count int) string {
	values := url.Values{"scope": {scopeList}, "list_channel": {strconv.FormatInt(f.channelID, 10)}, "replies": {f.replies}, "count": {strconv.Itoa(count)}}
	if f.archive {
		values.Set("archive", "1")
	}
	if f.year != 0 {
		values.Set("year", strconv.Itoa(f.year))
	}
	return values.Encode()
}

// readList reads the fields from scope.
func readList(values url.Values) (wholeList, bool) {
	channelID, channelErr := strconv.ParseInt(values.Get("list_channel"), 10, 64)
	count, countErr := strconv.Atoi(values.Get("count"))
	archive := values.Get("archive")
	filter, ok := topicFilter{channelID: channelID, archive: archive == "1"}.read(values)
	return wholeList{filter, count}, ok && channelErr == nil && countErr == nil && (archive == "" || archive == "1")
}

// list is the condition for all topics of the list. Its arguments and the arguments of matches are in args.
func (f topicFilter) list() string {
	part := inLists
	if f.archive {
		part = inArchive
	}
	return part + " AND " + visible + " AND ($2::bigint = 0 OR t.channel_id = $2)"
}

// matches is the condition of the two filters.
func (f topicFilter) matches() string {
	condition := "($3::int = 0 OR t.last_post_at < make_timestamptz($3 + 1, 1, 1, 0, 0, 0, $4::text))"
	switch f.replies {
	case noReplies:
		condition += " AND " + hasOnePost
	case fewReplies:
		condition += " AND " + hasFewPosts
	}
	return condition
}

func (f topicFilter) args(userID int64) []any {
	return []any{userID, f.channelID, f.year, clubtime.Zone.String()}
}

// order is the same as in the usual list.
func (f topicFilter) order() string {
	if f.channelID != 0 && !f.archive {
		return pinnedFirst
	}
	return newestFirst
}

// sortTopics shows a list in the mode «Выбрать темы». The filter has the channel and the part of the list.
func (h handler) sortTopics(w http.ResponseWriter, r *http.Request, list topicFilter, title string) {
	user, _ := auth.CurrentUser(r.Context())
	query, err := url.ParseQuery(r.URL.RawQuery)
	filter, isFilter := list.read(query)
	page, isPage := ui.ParsePage(query.Get("page"))
	if !user.IsAdmin() || err != nil || !isFilter || !isPage || query.Get(modeParam) != modeSort {
		http.NotFound(w, r)
		return
	}
	view := sortView{filter: filter, title: title}
	if view.years, view.count, err = countForSort(r.Context(), h.db, user.ID, filter); err != nil {
		h.fail(w, r, err)
		return
	}
	view.pages = newPages(filter.url(), page, view.count, topicsInSort)
	// An action can take away the last pages.
	if page > view.pages.last {
		http.Redirect(w, r, view.pages.url(view.pages.last), http.StatusFound) //nolint:gosec // the address is always a list of this section
		return
	}
	if view.topics, err = selectTopics(r.Context(), h.db, filter.list()+" AND "+filter.matches(), filter.order(), page, topicsInSort, filter.args(user.ID)...); err != nil {
		h.fail(w, r, err)
		return
	}
	channels, err := listChannels(r.Context(), h.db, user.ID, "")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	view.targets = sortTargets(channels, filter.channelID)
	for i, t := range view.topics {
		for _, target := range view.targets {
			if target.ID == t.ChannelID {
				view.topics[i].Audience = target.audienceKey()
			}
		}
	}
	templ.Handler(sortPage(view)).ServeHTTP(w, r)
}

// countForSort returns the years of the list from the newest one, and the number of topics that agree with both filters.
// The numbers of the years ignore the filters. The year of the filter is always there.
func countForSort(ctx context.Context, db DB, userID int64, f topicFilter) ([]yearCount, int, error) {
	rows, err := db.Query(ctx, `SELECT extract(year FROM t.last_post_at AT TIME ZONE $4)::int AS year, count(*), count(*) FILTER (WHERE `+f.matches()+`)
		FROM topics t JOIN channels c ON c.id = t.channel_id WHERE `+f.list()+" GROUP BY year ORDER BY year", f.args(userID)...)
	if err != nil {
		return nil, 0, fmt.Errorf("count topics by years: %w", err)
	}
	var years []yearCount
	var year, inYear, matching, sum, total int
	_, err = pgx.ForEachRow(rows, []any{&year, &inYear, &matching}, func() error {
		sum += inYear
		total += matching
		years = append(years, yearCount{year, sum})
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read the counts of topics by years: %w", err)
	}
	place, isThere := slices.BinarySearchFunc(years, f.year, func(y yearCount, year int) int { return y.year - year })
	if f.year != 0 && !isThere {
		before := 0
		if place > 0 {
			before = years[place-1].count
		}
		years = slices.Insert(years, place, yearCount{f.year, before})
	}
	slices.Reverse(years)
	return years, total, nil
}
