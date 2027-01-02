package channels

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	kindArticle    = "article"
	articlesOnPage = 24
	// topicButtons is the count of the channels that have their own button. The others are together in otherChannels.
	topicButtons  = 3
	otherChannels = "other"
)

var (
	yearFormat    = regexp.MustCompile(`^\d{4}$`)
	channelFormat = regexp.MustCompile(`^\d+$`)
)

// articleKey has the data for the filters and the counts. The fields have the order of the columns in listArticleKeys.
type articleKey struct {
	ID          int64
	PublishedAt time.Time
	ChannelID   int64
	ChannelName string
	// HasLargeCover is true for the candidates for the article of the day.
	HasLargeCover bool
}

func (a articleKey) channel() string { return strconv.FormatInt(a.ChannelID, 10) }

func (a articleKey) year() string { return strconv.Itoa(a.PublishedAt.In(clubtime.Zone).Year()) }

// articleRow has the fields in the order of the columns in listArticles.
type articleRow struct {
	ID          int64
	Title       string
	Cover       string
	CoverLarge  string
	Author      string
	Excerpt     string
	PublishedAt time.Time
	ChannelID   int64
	ChannelName string
	Comments    int
}

// articleFilter has the values from the address. An empty value selects everything.
type articleFilter struct {
	// channel is an ID or otherChannels.
	channel, year string
}

// articleTopic is a button of the filter. The channel is the value for the address.
type articleTopic struct {
	channel, name string
	count         int
}

type articlesView struct {
	filter articleFilter
	// total and since describe all articles that the person can see.
	total  int
	since  string
	topics []articleTopic
	years  []string
	// ofDay is nil on a page without the large block.
	ofDay    *articleRow
	articles []articleRow
	// name and count describe the articles for the filter on all pages.
	name  string
	count int
	pages pages
}

// connectedTopic has the fields in the order of the columns in listConnected.
type connectedTopic struct {
	ID    int64
	Title string
	Kind  string
	// IsSource is true for the topic that a person connected with topics of the forum, and false for a topic of the forum.
	IsSource bool
}

func (c connectedTopic) label() string {
	if c.Kind == kindArticle {
		return "Статья"
	}
	return "Связанная тема"
}

// parseArticleFilter returns false for a value that cannot be a filter. An unknown channel is correct,
// because the answer must not show which channels exist.
func parseArticleFilter(query url.Values) (articleFilter, bool) {
	filter := articleFilter{channel: query.Get("channel"), year: query.Get("year")}
	if filter.year != "" && !yearFormat.MatchString(filter.year) {
		return articleFilter{}, false
	}
	if filter.channel != "" && filter.channel != otherChannels {
		// A number that is too large gives the largest ID, which is also a channel that does not exist.
		id, _ := strconv.ParseInt(filter.channel, 10, 64)
		if !channelFormat.MatchString(filter.channel) || id == 0 {
			return articleFilter{}, false
		}
		filter.channel = strconv.FormatInt(id, 10)
	}
	return filter, true
}

func (f articleFilter) url() string {
	query := url.Values{}
	if f.channel != "" {
		query.Set("channel", f.channel)
	}
	if f.year != "" {
		query.Set("year", f.year)
	}
	if len(query) == 0 {
		return ui.ArticlesPath
	}
	return ui.ArticlesPath + "?" + query.Encode()
}

func (f articleFilter) withChannel(channel string) articleFilter {
	f.channel = channel
	return f
}

// apply selects the articles. The topics are the buttons for all articles.
func (f articleFilter) apply(keys []articleKey, topics []articleTopic) []articleKey {
	var found []articleKey
	for _, key := range keys {
		isFound := f.channel == "" || f.channel == key.channel()
		if f.channel == otherChannels {
			isFound = !slices.ContainsFunc(topics, func(t articleTopic) bool { return t.channel == key.channel() })
		}
		if isFound && (f.year == "" || f.year == key.year()) {
			found = append(found, key)
		}
	}
	return found
}

// name describes the found articles. A channel that has none keeps the general name, so its own name stays closed.
func (f articleFilter) name(found []articleKey) string {
	name := "Статьи"
	if f.channel == otherChannels {
		name = "Другое"
	} else if f.channel != "" && len(found) > 0 {
		name = found[0].ChannelName
	}
	if f.year != "" {
		name += " за " + f.year
	}
	return name
}

// articleTopics returns the channels with the most articles, and one button for all others.
func articleTopics(keys []articleKey) []articleTopic {
	counts := map[int64]int{}
	names := map[int64]string{}
	for _, key := range keys {
		counts[key.ChannelID]++
		names[key.ChannelID] = key.ChannelName
	}
	ids := slices.SortedFunc(maps.Keys(counts), func(a, b int64) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	var topics []articleTopic
	other := articleTopic{channel: otherChannels, name: "Другое"}
	for i, id := range ids {
		if i < topicButtons {
			topics = append(topics, articleTopic{strconv.FormatInt(id, 10), names[id], counts[id]})
		} else {
			other.count += counts[id]
		}
	}
	if other.count > 0 {
		topics = append(topics, other)
	}
	return topics
}

// articleYears returns the years from the newest one. The year from the address is always there.
func articleYears(keys []articleKey, selected string) []string {
	var years []string
	if selected != "" {
		years = append(years, selected)
	}
	for _, key := range keys {
		years = append(years, key.year())
	}
	slices.Sort(years)
	years = slices.Compact(years)
	slices.Reverse(years)
	return years
}

// articleOfDay returns 0 if there are no candidates. Each day in club time has the next article in an order that looks
// random, but depends only on the IDs. So an article comes again only after all the others.
func articleOfDay(keys []articleKey, now time.Time) int64 {
	type candidate struct {
		id   int64
		hash [sha256.Size]byte
	}
	var candidates []candidate
	for _, key := range keys {
		if key.HasLargeCover {
			candidates = append(candidates, candidate{key.ID, sha256.Sum256(strconv.AppendInt(nil, key.ID, 10))})
		}
	}
	if len(candidates) == 0 {
		return 0
	}
	slices.SortFunc(candidates, func(a, b candidate) int { return bytes.Compare(a.hash[:], b.hash[:]) })
	const secondsInDay = 24 * 60 * 60
	_, offset := now.In(clubtime.Zone).Zone()
	day := (now.Unix() + int64(offset)) / secondsInDay
	return candidates[day%int64(len(candidates))].id
}

func (h handler) listArticles(w http.ResponseWriter, r *http.Request) {
	// URL.Query drops a damaged parameter, so the page would show articles that the address does not ask for.
	query, err := url.ParseQuery(r.URL.RawQuery)
	filter, filterOK := parseArticleFilter(query)
	page, pageOK := ui.ParsePage(query.Get("page"))
	if err != nil || !filterOK || !pageOK {
		http.NotFound(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	keys, err := listArticleKeys(r.Context(), h.db, user.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	view := articlesView{filter: filter, total: len(keys), topics: articleTopics(keys), years: articleYears(keys, filter.year)}
	found := filter.apply(keys, view.topics)
	view.name, view.count = filter.name(found), len(found)
	view.pages = newPages(filter.url(), page, view.count, articlesOnPage)
	if page > view.pages.last {
		http.NotFound(w, r)
		return
	}
	if len(keys) > 0 {
		view.since = keys[len(keys)-1].year()
	}
	var ids []int64
	for _, key := range found[(page-1)*articlesOnPage : min(page*articlesOnPage, len(found))] {
		ids = append(ids, key.ID)
	}
	if view.articles, err = listArticles(r.Context(), h.db, user.ID, ids); err != nil {
		h.fail(w, r, err)
		return
	}
	if id := articleOfDay(keys, time.Now()); id != 0 && page == 1 && filter == (articleFilter{}) {
		ofDay, err := listArticles(r.Context(), h.db, user.ID, []int64{id})
		if err != nil {
			h.fail(w, r, err)
			return
		}
		if len(ofDay) > 0 {
			view.ofDay = &ofDay[0]
		}
	}
	templ.Handler(articlesPage(view)).ServeHTTP(w, r)
}

const (
	fromArticles = ` FROM topics t JOIN channels c ON c.id = t.channel_id
		JOIN posts p ON p.id = (SELECT min(id) FROM posts WHERE topic_id = t.id)
		LEFT JOIN users u ON u.id = p.author_id
		WHERE t.kind = 'article' AND t.deleted_at IS NULL AND ` + visible
	// The date of the leader is the date of publication.
	articleOrder = " ORDER BY p.created_at DESC, p.id DESC"
)

// listArticleKeys returns all articles that the person can see, from the newest one.
func listArticleKeys(ctx context.Context, db DB, userID int64) ([]articleKey, error) {
	rows, err := db.Query(ctx, "SELECT t.id, p.created_at, c.id, c.name, t.cover_large IS NOT NULL"+fromArticles+articleOrder, userID)
	if err != nil {
		return nil, fmt.Errorf("select the keys of articles: %w", err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowToStructByPos[articleKey])
	if err != nil {
		return nil, fmt.Errorf("read the keys of articles: %w", err)
	}
	return keys, nil
}

func listArticles(ctx context.Context, db DB, userID int64, ids []int64) ([]articleRow, error) {
	rows, err := db.Query(ctx, `SELECT t.id, t.title, coalesce(t.cover, ''), coalesce(t.cover_large, ''), `+postAuthor+`, p.excerpt, p.created_at, c.id, c.name,
			(SELECT count(*) - 1 FROM posts WHERE topic_id = t.id)`+fromArticles+" AND t.id = ANY($2)"+articleOrder, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("select articles: %w", err)
	}
	articles, err := pgx.CollectRows(rows, pgx.RowToStructByPos[articleRow])
	if err != nil {
		return nil, fmt.Errorf("read articles: %w", err)
	}
	return articles, nil
}

// listConnected returns only the topics that the person can see, so the others leave no sign. Deleted topics are not
// there for admins too.
func listConnected(ctx context.Context, db DB, userID, topicID int64) ([]connectedTopic, error) {
	rows, err := db.Query(ctx, `SELECT t.id, t.title, t.kind, a.article_id = t.id FROM article_topics a
		JOIN topics t ON t.id = a.topic_id AND a.article_id = $2 OR t.id = a.article_id AND a.topic_id = $2
		JOIN channels c ON c.id = t.channel_id
		WHERE $2 IN (a.article_id, a.topic_id) AND t.deleted_at IS NULL AND `+visible+" ORDER BY t.id", userID, topicID)
	if err != nil {
		return nil, fmt.Errorf("select connected topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, pgx.RowToStructByPos[connectedTopic])
	if err != nil {
		return nil, fmt.Errorf("read connected topics: %w", err)
	}
	return topics, nil
}
