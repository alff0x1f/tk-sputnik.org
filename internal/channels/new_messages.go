package channels

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

// newMessage is a comment that the member did not see yet.
type newMessage struct {
	ID int64
	// GroupID is the first-level comment. The order of the topic is by GroupID, then by ID.
	GroupID int64
	Page    int
}

// newMessageList is the form for the script: the ID, the group and the page of each message.
func newMessageList(messages []newMessage) string {
	parts := make([]string, len(messages))
	for i, m := range messages {
		parts[i] = fmt.Sprintf("%d:%d:%d", m.ID, m.GroupID, m.Page)
	}
	return strings.Join(parts, " ")
}

// isUnseen is the condition for a post p of other people after the visit v of the user $1. Imported posts have no source.
const isUnseen = `p.topic_id = v.topic_id AND p.id > v.last_post_id AND p.source IS NOT NULL AND p.author_id IS DISTINCT FROM v.user_id
	AND NOT EXISTS (SELECT FROM post_reads WHERE user_id = v.user_id AND post_id = p.id)`

// startVisit does nothing if the member was in the topic before.
func startVisit(ctx context.Context, db DB, userID, topicID, lastPostID int64) error {
	_, err := db.Exec(ctx, "INSERT INTO topic_visits (user_id, topic_id, last_post_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING",
		userID, topicID, lastPostID)
	if err != nil {
		return fmt.Errorf("start the visit: %w", err)
	}
	return nil
}

// listNew returns the messages in the order of the topic.
func listNew(ctx context.Context, db DB, userID, topicID int64) ([]newMessage, error) {
	rows, err := db.Query(ctx, `WITH unseen AS (
			SELECT p.id, coalesce(p.parent_id, p.id) AS group_id FROM topic_visits v JOIN posts p ON `+isUnseen+`
			WHERE v.user_id = $1 AND v.topic_id = $2
		), groups AS (
			SELECT id, row_number() OVER (ORDER BY id) - 2 AS position FROM posts
			WHERE topic_id = $2 AND parent_id IS NULL AND EXISTS (SELECT FROM unseen)
		)
		SELECT unseen.id, group_id, 1 + groups.position / $3 FROM unseen JOIN groups ON groups.id = group_id ORDER BY group_id, unseen.id`,
		userID, topicID, commentsOnPage)
	if err != nil {
		return nil, fmt.Errorf("select new messages: %w", err)
	}
	messages, err := pgx.CollectRows(rows, pgx.RowToStructByPos[newMessage])
	if err != nil {
		return nil, fmt.Errorf("read new messages: %w", err)
	}
	return messages, nil
}

// markSeen ignores the IDs that are not new messages of the topic.
func markSeen(ctx context.Context, db DB, userID, topicID int64, ids []int64) error {
	_, err := db.Exec(ctx, `INSERT INTO post_reads (user_id, post_id)
		SELECT v.user_id, p.id FROM topic_visits v JOIN posts p ON `+isUnseen+`
		WHERE v.user_id = $1 AND v.topic_id = $2 AND p.id = ANY($3) ON CONFLICT DO NOTHING`, userID, topicID, ids)
	if err != nil {
		return fmt.Errorf("mark seen messages: %w", err)
	}
	return nil
}

func (h handler) saveSeen(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	topicID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormSize)
	if err := r.ParseForm(); err != nil || r.PostForm.Get("user") != strconv.FormatInt(user.ID, 10) {
		http.Error(w, "wrong form", http.StatusBadRequest)
		return
	}
	var ids []int64
	for value := range strings.FieldsSeq(r.PostForm.Get("ids")) {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			http.Error(w, "wrong ID", http.StatusBadRequest)
			return
		}
		ids = append(ids, id)
	}
	if _, err := findTopic(r.Context(), h.db, user.ID, topicID); err != nil {
		h.failFind(w, r, "topic", err)
		return
	}
	if err := markSeen(r.Context(), h.db, user.ID, topicID, ids); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
