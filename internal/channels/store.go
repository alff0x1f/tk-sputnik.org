package channels

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

// DB is the part of the connection pool that this package uses.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// channel is a channel as one person sees it. The fields have the order of the columns in selectChannels.
type channel struct {
	ID          int64
	Name        string
	Description string
	// Audience is empty for a channel that all people see.
	Audience string
	InMenu   bool
}

const (
	// visible selects the channels that a person can see. Every query on channels must use it.
	// $1 is the ID of the person, or 0 for a guest.
	visible = `c.hidden_at IS NULL AND (c.audience = 'all'
		OR c.audience = 'members' AND $1::bigint <> 0
		OR EXISTS (SELECT FROM group_members m WHERE m.group_id = c.group_id AND m.user_id = $1)
		OR EXISTS (SELECT FROM users u WHERE u.id = $1 AND u.role IN ('owner', 'admin')))`

	// inMenu is always true for a guest.
	inMenu = "NOT EXISTS (SELECT FROM channel_menu_removals r WHERE r.channel_id = c.id AND r.user_id = $1)"

	selectChannels = `SELECT c.id, c.name, c.description,
			CASE c.audience WHEN 'all' THEN '' WHEN 'members' THEN 'Только участники' ELSE g.name END, ` + inMenu + `
		FROM channels c LEFT JOIN groups g ON g.id = c.group_id
		WHERE ` + visible

	selectMenu = "SELECT c.id, c.name FROM channels c WHERE " + visible + " AND " + inMenu + " ORDER BY c.position"
)

// listChannels returns all visible channels for an empty search. strpos has no special characters, unlike LIKE.
func listChannels(ctx context.Context, db DB, userID int64, search string) ([]channel, error) {
	rows, err := db.Query(ctx, selectChannels+` AND (strpos(lower(c.name), lower($2)) > 0 OR strpos(lower(c.description), lower($2)) > 0)
		ORDER BY c.position`, userID, search)
	if err != nil {
		return nil, fmt.Errorf("select channels: %w", err)
	}
	channels, err := pgx.CollectRows(rows, pgx.RowToStructByPos[channel])
	if err != nil {
		return nil, fmt.Errorf("read channels: %w", err)
	}
	return channels, nil
}

// findChannel returns pgx.ErrNoRows if the person cannot see the channel.
func findChannel(ctx context.Context, db DB, userID, id int64) (channel, error) {
	rows, err := db.Query(ctx, selectChannels+" AND c.id = $2", userID, id)
	if err != nil {
		return channel{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[channel])
}

func listMenu(ctx context.Context, db DB, userID int64) ([]ui.MenuChannel, error) {
	rows, err := db.Query(ctx, selectMenu, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ui.MenuChannel])
}

func addToMenu(ctx context.Context, db DB, userID, id int64) error {
	_, err := db.Exec(ctx, `DELETE FROM channel_menu_removals r USING channels c
		WHERE r.channel_id = c.id AND r.user_id = $1 AND c.id = $2 AND `+visible, userID, id)
	if err != nil {
		return fmt.Errorf("add to menu: %w", err)
	}
	return nil
}

func removeFromMenu(ctx context.Context, db DB, userID, id int64) error {
	_, err := db.Exec(ctx, `INSERT INTO channel_menu_removals (user_id, channel_id)
		SELECT $1, c.id FROM channels c WHERE c.id = $2 AND `+visible+" ON CONFLICT DO NOTHING", userID, id)
	if err != nil {
		return fmt.Errorf("remove from menu: %w", err)
	}
	return nil
}
