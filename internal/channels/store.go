package channels

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/alff0x1f/tk-sputnik.org/internal/ui"
)

// DB is the part of the connection pool that this package uses. A transaction has the same methods.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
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
	// AudienceKind is the value from the database, and GroupID is 0 if the audience is not a group.
	AudienceKind string
	GroupID      int64
}

const (
	// visible selects the channels that a person can see. Every query on channels must use it.
	// $1 is the ID of the person, or 0 for a guest.
	visible = `c.hidden_at IS NULL AND (c.audience = 'all'
		OR c.audience = 'members' AND $1::bigint <> 0
		OR EXISTS (SELECT FROM group_members m WHERE m.group_id = c.group_id AND m.user_id = $1)
		OR ` + isAdmin + `)`

	isAdmin = "EXISTS (SELECT FROM users u WHERE u.id = $1 AND u.role IN ('owner', 'admin'))"

	// visibleTopic selects the topics t that a person can open. A query on one topic must use it.
	visibleTopic = visible + " AND (t.deleted_at IS NULL OR " + isAdmin + ")"

	// A list of topics must use inLists or inArchive. They do not check the access to the channel.
	inLists   = "t.last_post_id IS NOT NULL AND t.deleted_at IS NULL AND t.archived_at IS NULL"
	inArchive = "t.last_post_id IS NOT NULL AND t.deleted_at IS NULL AND t.archived_at IS NOT NULL"

	// inMenu uses the default of the admins if the person made no choice. A guest never has a choice.
	inMenu = "coalesce((SELECT m.in_menu FROM channel_menu_choices m WHERE m.channel_id = c.id AND m.user_id = $1), c.in_menu)"

	selectChannels = `SELECT c.id, c.name, c.description,
			CASE c.audience WHEN 'all' THEN '' WHEN 'members' THEN 'Только участники' ELSE g.name END, ` + inMenu + `, c.audience, coalesce(c.group_id, 0)
		FROM channels c LEFT JOIN groups g ON g.id = c.group_id
		WHERE ` + visible

	selectMenu = "SELECT c.id, c.name, (SELECT count(*) FROM topics t WHERE t.channel_id = c.id AND " + inLists + ") FROM channels c WHERE " + visible + " AND " + inMenu + " ORDER BY c.position"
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

// chooseMenu saves the choice also if it is the same as the default, so a later change of the default does not affect it.
func chooseMenu(ctx context.Context, db DB, userID, id int64, inMenu bool) error {
	_, err := db.Exec(ctx, `INSERT INTO channel_menu_choices (user_id, channel_id, in_menu)
		SELECT $1, c.id, $3 FROM channels c WHERE c.id = $2 AND `+visible+`
		ON CONFLICT (user_id, channel_id) DO UPDATE SET in_menu = excluded.in_menu`, userID, id, inMenu)
	if err != nil {
		return fmt.Errorf("choose menu: %w", err)
	}
	return nil
}
