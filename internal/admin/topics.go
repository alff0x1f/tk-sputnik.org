package admin

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const (
	topicsPath   = "/admin/topics/"
	topicsOnPage = 25
)

// deletedTopic has the fields in the order of the columns in listDeletedTopics.
type deletedTopic struct {
	ID        int64
	Title     string
	Channel   string
	DeletedBy string
	DeletedAt time.Time
}

type deletedList struct {
	topics      []deletedTopic
	page, pages int
}

func (h handler) deletedTopics(w http.ResponseWriter, r *http.Request) {
	page, ok := ui.ParsePage(r.URL.Query().Get("page"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	count, err := countDeletedTopics(r.Context(), h.db)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	list := deletedList{page: page, pages: max(1, (count+topicsOnPage-1)/topicsOnPage)}
	if page > list.pages {
		// The last topic of the last page can return to its channel, and then the admin loads this page again.
		http.Redirect(w, r, deletedURL(list.pages), http.StatusFound)
		return
	}
	if list.topics, err = listDeletedTopics(r.Context(), h.db, page); err != nil {
		h.fail(w, r, err)
		return
	}
	templ.Handler(deletedTopicsPage(list)).ServeHTTP(w, r)
}

func deletedURL(page int) string {
	if page == 1 {
		return topicsPath
	}
	return topicsPath + "?page=" + strconv.Itoa(page)
}

func topicURL(id int64) string { return ui.TopicsPath + formatID(id) + "/" }

// Nobody can open the topics of a hidden channel, so they are not in the list.
const fromDeletedTopics = ` FROM topics t JOIN channels c ON c.id = t.channel_id AND c.hidden_at IS NULL
	JOIN users u ON u.id = t.deleted_by WHERE t.deleted_at IS NOT NULL`

func countDeletedTopics(ctx context.Context, db DB) (int, error) {
	var count int
	if err := db.QueryRow(ctx, "SELECT count(*)"+fromDeletedTopics).Scan(&count); err != nil {
		return 0, fmt.Errorf("count deleted topics: %w", err)
	}
	return count, nil
}

func listDeletedTopics(ctx context.Context, db DB, page int) ([]deletedTopic, error) {
	rows, err := db.Query(ctx, "SELECT t.id, t.title, c.name, u.username, t.deleted_at"+fromDeletedTopics+
		" ORDER BY t.deleted_at DESC, t.id DESC LIMIT $1 OFFSET $2", topicsOnPage, (page-1)*topicsOnPage)
	if err != nil {
		return nil, fmt.Errorf("select deleted topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, pgx.RowToStructByPos[deletedTopic])
	if err != nil {
		return nil, fmt.Errorf("read deleted topics: %w", err)
	}
	return topics, nil
}
