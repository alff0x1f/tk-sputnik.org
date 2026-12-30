package channels

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const kindArticle = "article"

// articleRow has the fields in the order of the columns in listArticles.
type articleRow struct {
	ID          int64
	Title       string
	Cover       string
	Author      string
	Excerpt     string
	PublishedAt time.Time
	ChannelID   int64
	ChannelName string
	Comments    int
}

type articlesView struct {
	articles []articleRow
	pages    pages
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

func (h handler) listArticles(w http.ResponseWriter, r *http.Request) {
	page, ok := ui.ParsePage(r.URL.Query().Get("page"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	user, _ := auth.CurrentUser(r.Context())
	count, err := countArticles(r.Context(), h.db, user.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	view := articlesView{pages: newPages(ui.ArticlesPath, page, count, topicsOnPage)}
	if page > view.pages.last {
		http.NotFound(w, r)
		return
	}
	if view.articles, err = listArticles(r.Context(), h.db, user.ID, page); err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(articlesPage(view)).ServeHTTP(w, r)
}

func countArticles(ctx context.Context, db DB, userID int64) (int, error) {
	rows, err := db.Query(ctx, "SELECT count(*) FROM topics t JOIN channels c ON c.id = t.channel_id WHERE t.kind = 'article' AND "+visible, userID)
	if err != nil {
		return 0, fmt.Errorf("count articles: %w", err)
	}
	count, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[int])
	if err != nil {
		return 0, fmt.Errorf("read the count of articles: %w", err)
	}
	return count, nil
}

// listArticles uses the date of the leader, which is the date of publication.
func listArticles(ctx context.Context, db DB, userID int64, page int) ([]articleRow, error) {
	rows, err := db.Query(ctx, `SELECT t.id, t.title, coalesce(t.cover, ''), `+postAuthor+`, p.excerpt, p.created_at, c.id, c.name,
			(SELECT count(*) - 1 FROM posts WHERE topic_id = t.id)
		FROM topics t JOIN channels c ON c.id = t.channel_id
		JOIN posts p ON p.id = (SELECT min(id) FROM posts WHERE topic_id = t.id)
		LEFT JOIN users u ON u.id = p.author_id
		WHERE t.kind = 'article' AND `+visible+`
		ORDER BY p.created_at DESC, p.id DESC LIMIT $2 OFFSET $3`, userID, topicsOnPage, (page-1)*topicsOnPage)
	if err != nil {
		return nil, fmt.Errorf("select articles: %w", err)
	}
	articles, err := pgx.CollectRows(rows, pgx.RowToStructByPos[articleRow])
	if err != nil {
		return nil, fmt.Errorf("read articles: %w", err)
	}
	return articles, nil
}

// listConnected returns only the topics that the person can see, so the others leave no sign.
func listConnected(ctx context.Context, db DB, userID, topicID int64) ([]connectedTopic, error) {
	rows, err := db.Query(ctx, `SELECT t.id, t.title, t.kind, a.article_id = t.id FROM article_topics a
		JOIN topics t ON t.id = a.topic_id AND a.article_id = $2 OR t.id = a.article_id AND a.topic_id = $2
		JOIN channels c ON c.id = t.channel_id
		WHERE $2 IN (a.article_id, a.topic_id) AND `+visible+" ORDER BY t.id", userID, topicID)
	if err != nil {
		return nil, fmt.Errorf("select connected topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, pgx.RowToStructByPos[connectedTopic])
	if err != nil {
		return nil, fmt.Errorf("read connected topics: %w", err)
	}
	return topics, nil
}
