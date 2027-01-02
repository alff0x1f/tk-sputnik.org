package channels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

const (
	actionMove = "move"
	// actionMoveBack is the undo of a move. Each topic has its own target.
	actionMoveBack = "move-back"

	isUsual    = "old.archived_at IS NULL AND old.deleted_at IS NULL"
	isArchived = "old.archived_at IS NOT NULL AND old.deleted_at IS NULL"
)

var errNoTarget = errors.New("the target channel is not visible")

// topicAction changes the topics for which the condition is true. In the condition, old is the topic before the change.
type topicAction struct {
	set, condition string
}

// topicActions are all actions that need only the IDs of the topics. The arguments are in changeTopics.
var topicActions = map[string]topicAction{
	"pin":       {"pinned = true", isUsual + " AND NOT old.pinned"},
	"unpin":     {"pinned = false", isUsual + " AND old.pinned"},
	"close":     {"closed = true", isUsual + " AND NOT old.closed"},
	"open":      {"closed = false", isUsual + " AND old.closed"},
	"archive":   {"archived_at = now()", isUsual},
	"unarchive": {"archived_at = NULL", isArchived},
	"delete":    {"deleted_at = now(), deleted_by = $1", "old.deleted_at IS NULL"},
	"restore":   {"deleted_at = NULL, deleted_by = NULL", "old.deleted_at IS NOT NULL"},
}

// topicChange is a request for one action.
type topicChange struct {
	action string
	topics []int64
	// channelID is the target of a move. For the undo of a move, it is the channel that the topics must still be in.
	channelID int64
	// oldChannels has the targets for the undo of a move, in the order of the topics.
	oldChannels []int64
}

// changedTopics is the answer to the browser. It has all data for the undo.
type changedTopics struct {
	Topics []int64 `json:"topics"`
	// OldChannels is in the order of Topics. Only a move has it.
	OldChannels []int64 `json:"old_channels,omitempty"`
}

func (h handler) changeTopics(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.CurrentUser(r.Context())
	if !user.IsAdmin() {
		http.NotFound(w, r)
		return
	}
	change, err := readChange(w, r, user)
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	changed, err := changeTopics(r.Context(), h.db, user.ID, change)
	if errors.Is(err, errNoTarget) {
		err = invalid("Канал не найден или скрыт. Обновите страницу.")
	}
	if err != nil {
		h.failMessage(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(changed)
}

func readChange(w http.ResponseWriter, r *http.Request, user auth.User) (topicChange, error) {
	wrong := problem{http.StatusBadRequest, "Запрос пришёл с ошибкой. Обновите страницу и попробуйте ещё раз."}
	r.Body = http.MaxBytesReader(w, r.Body, maxTextRequest)
	if err := r.ParseForm(); err != nil {
		return topicChange{}, wrong
	}
	if r.PostForm.Get("user") != strconv.FormatInt(user.ID, 10) {
		return topicChange{}, errOtherUser
	}
	change := topicChange{action: r.PostForm.Get("action")}
	var err error
	if change.topics, err = parseIDs(r.PostForm.Get("topics")); err != nil {
		return topicChange{}, wrong
	}
	if _, ok := topicActions[change.action]; ok {
		return change, nil
	}
	if change.action != actionMove && change.action != actionMoveBack {
		return topicChange{}, wrong
	}
	if change.channelID, err = strconv.ParseInt(r.PostForm.Get("channel"), 10, 64); err != nil {
		return topicChange{}, wrong
	}
	if change.action == actionMoveBack {
		if change.oldChannels, err = parseIDs(r.PostForm.Get("old_channels")); err != nil || len(change.oldChannels) != len(change.topics) {
			return topicChange{}, wrong
		}
	}
	return change, nil
}

// parseIDs reads numbers with spaces between them.
func parseIDs(value string) ([]int64, error) {
	ids := []int64{}
	for field := range strings.FieldsSeq(value) {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// changeTopics skips the topics that the person cannot see and the topics for which the action has no effect.
// It returns errNoTarget if a target of a move is not visible.
func changeTopics(ctx context.Context, db DB, userID int64, change topicChange) (changedTopics, error) {
	action, from, targets := topicActions[change.action], "", []int64(nil)
	args := []any{userID, change.topics}
	switch change.action {
	case actionMove:
		targets = []int64{change.channelID}
		action = topicAction{"channel_id = $3", "old.deleted_at IS NULL AND old.channel_id <> $3"}
		args = append(args, change.channelID)
	case actionMoveBack:
		targets = change.oldChannels
		from = " JOIN unnest($2::bigint[], $4::bigint[]) AS back (id, channel_id) ON back.id = old.id"
		action = topicAction{"channel_id = back.channel_id", "old.deleted_at IS NULL AND old.channel_id = $3 AND back.channel_id <> $3"}
		args = append(args, change.channelID, change.oldChannels)
	}
	var changed changedTopics
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// The order is the same as in the trigger update_last_posts. The UPDATE is a separate statement, so it sees the
		// changes from before the lock.
		if _, err := tx.Exec(ctx, "SELECT FROM topics WHERE id = ANY($1) ORDER BY id FOR NO KEY UPDATE", change.topics); err != nil {
			return fmt.Errorf("lock topics: %w", err)
		}
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT FROM unnest($2::bigint[]) AS target (id)
			WHERE NOT EXISTS (SELECT FROM channels c WHERE c.id = target.id AND `+visible+"))", userID, targets).Scan(&ok); err != nil {
			return fmt.Errorf("check the targets: %w", err)
		}
		if !ok {
			return errNoTarget
		}
		rows, err := tx.Query(ctx, `WITH changed AS (
				UPDATE topics t SET `+action.set+` FROM topics old JOIN channels c ON c.id = old.channel_id`+from+`
				WHERE t.id = old.id AND old.id = ANY($2) AND `+action.condition+" AND "+visible+`
				RETURNING t.id, old.channel_id
			) SELECT coalesce(array_agg(id ORDER BY id), '{}') AS topics, coalesce(array_agg(channel_id ORDER BY id), '{}') AS old_channels FROM changed`, args...)
		if err != nil {
			return fmt.Errorf("change topics: %w", err)
		}
		if changed, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[changedTopics]); err != nil {
			return fmt.Errorf("read the changed topics: %w", err)
		}
		return nil
	})
	if change.action != actionMove {
		changed.OldChannels = nil
	}
	return changed, err
}
