package channels

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

const oldPath = "/forum/"

// oldTopic finds a topic by its old ID. A topic that moved to a different old forum has two such IDs.
const oldTopic = "(SELECT id FROM topics WHERE phpbb_id = $2 UNION ALL SELECT topic_id FROM phpbb_moved_topics WHERE phpbb_id = $2)"

// showOld opens the old addresses, which are still in other sites and in search engines.
func (h handler) showOld(topic bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, _ := auth.CurrentUser(r.Context())
		// A browser does not send the fragment.
		for _, target := range phpbb.Targets(topic, r.URL.Query(), "") {
			address, err := findOld(r.Context(), h.db, user.ID, target)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				h.fail(w, r, fmt.Errorf("find old address: %w", err))
				return
			}
			// The most exact target exists. If it is closed, a less exact one must not show that.
			if address == "" {
				break
			}
			http.Redirect(w, r, address, http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}
}

// findOld returns pgx.ErrNoRows for an unknown target, and an empty address if the person cannot see it.
func findOld(ctx context.Context, db DB, userID int64, target phpbb.Target) (string, error) {
	query, id, url, condition := "", "p.id", postURL, visibleTopic
	args := []any{userID, target.ID}
	switch target.Kind {
	case phpbb.TargetPost:
		query = "posts p JOIN topics t ON t.id = p.topic_id JOIN channels c ON c.id = t.channel_id WHERE p.phpbb_id = $2"
	case phpbb.TargetStart:
		query = "posts p JOIN topics t ON t.id = p.topic_id JOIN channels c ON c.id = t.channel_id WHERE t.id = " + oldTopic +
			" ORDER BY p.id LIMIT 1 OFFSET $3"
		args = append(args, target.Start)
	case phpbb.TargetTopic:
		query, id, url = "topics t JOIN channels c ON c.id = t.channel_id WHERE t.id = "+oldTopic, "t.id", topicURL
	case phpbb.TargetForum:
		query, id, url, condition = "channels c JOIN phpbb_forums f ON f.channel_id = c.id WHERE f.phpbb_id = $2", "c.id", ui.ChannelURL, visible
	}
	rows, err := db.Query(ctx, "SELECT "+id+", "+condition+" FROM "+query, args...)
	if err != nil {
		return "", err
	}
	type result struct {
		ID      int64
		Visible bool
	}
	found, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[result])
	if err != nil || !found.Visible {
		return "", err
	}
	return url(found.ID), nil
}
