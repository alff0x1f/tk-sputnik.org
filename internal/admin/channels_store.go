package admin

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const (
	audienceAll     = "all"
	audienceMembers = "members"
	audienceGroup   = "group"

	channelNameIndex = "channels_name_key"

	up   = -1
	down = 1
)

// channel has the fields in the order of the columns in selectChannels.
type channel struct {
	ID          int64
	Name        string
	Description string
	Audience    string
	// GroupID and GroupName are empty if the audience is not a group.
	GroupID   *int64
	GroupName string
	Hidden    bool
	// InMenu is the default for people without their own choice.
	InMenu bool
}

const selectChannels = `SELECT c.id, c.name, c.description, c.audience, c.group_id, coalesce(g.name, ''), c.hidden_at IS NOT NULL, c.in_menu
	FROM channels c LEFT JOIN groups g ON g.id = c.group_id`

func listChannels(ctx context.Context, db DB) ([]channel, error) {
	rows, err := db.Query(ctx, selectChannels+" ORDER BY c.position")
	if err != nil {
		return nil, fmt.Errorf("select channels: %w", err)
	}
	channels, err := pgx.CollectRows(rows, pgx.RowToStructByPos[channel])
	if err != nil {
		return nil, fmt.Errorf("read channels: %w", err)
	}
	return channels, nil
}

// findChannel returns pgx.ErrNoRows for an unknown channel.
func findChannel(ctx context.Context, db DB, id int64) (channel, error) {
	rows, err := db.Query(ctx, selectChannels+" WHERE c.id = $1", id)
	if err != nil {
		return channel{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[channel])
}

// changeOrder runs the change alone, so it sees the positions that the previous change left.
func changeOrder(ctx context.Context, db DB, change func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE channels IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return fmt.Errorf("lock channels: %w", err)
		}
		return change(tx)
	})
}

// insertChannel puts the channel at the end of the list.
func insertChannel(ctx context.Context, db DB, c channel) error {
	return changeOrder(ctx, db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO channels (name, description, audience, group_id, position)
			SELECT $1, $2, $3, $4, coalesce(max(position), 0) + 1 FROM channels`, c.Name, c.Description, c.Audience, c.GroupID)
		return channelError("insert channel", err)
	})
}

// updateChannel returns errAudienceChanged if the channel does not have the audience of old any more.
func updateChannel(ctx context.Context, db DB, old, c channel) error {
	tag, err := db.Exec(ctx, `UPDATE channels SET name = $2, description = $3, audience = $4, group_id = $5
		WHERE id = $1 AND audience = $6 AND group_id IS NOT DISTINCT FROM $7`,
		old.ID, c.Name, c.Description, c.Audience, c.GroupID, old.Audience, old.GroupID)
	if err == nil && tag.RowsAffected() == 0 {
		return errAudienceChanged
	}
	return channelError("update channel", err)
}

func channelError(action string, err error) error {
	switch {
	case err == nil:
		return nil
	case violates(err, uniqueViolation, channelNameIndex):
		return errNameTaken
	case violates(err, foreignKeyViolation, channelGroupKey):
		return errUnknownGroup
	}
	return fmt.Errorf("%s: %w", action, err)
}

// moveChannel exchanges the channel with its neighbor. It does nothing at the end of the list.
func moveChannel(ctx context.Context, db DB, id int64, direction int) error {
	return changeOrder(ctx, db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE channels c
			SET position = CASE c.id WHEN moved.id THEN neighbor.position ELSE moved.position END
			FROM channels moved CROSS JOIN LATERAL (
				SELECT n.id, n.position FROM channels n
				WHERE (n.position - moved.position) * $2::bigint > 0
				ORDER BY (n.position - moved.position) * $2::bigint LIMIT 1
			) neighbor
			WHERE moved.id = $1 AND c.id IN (moved.id, neighbor.id)`, id, direction)
		if err != nil {
			return fmt.Errorf("move channel: %w", err)
		}
		return nil
	})
}

func hideChannel(ctx context.Context, db DB, id int64, hidden bool) error {
	_, err := db.Exec(ctx, "UPDATE channels SET hidden_at = CASE WHEN $2 THEN coalesce(hidden_at, now()) END WHERE id = $1", id, hidden)
	if err != nil {
		return fmt.Errorf("hide channel: %w", err)
	}
	return nil
}

func setDefaultMenu(ctx context.Context, db DB, id int64, inMenu bool) error {
	if _, err := db.Exec(ctx, "UPDATE channels SET in_menu = $2 WHERE id = $1", id, inMenu); err != nil {
		return fmt.Errorf("set default menu: %w", err)
	}
	return nil
}
