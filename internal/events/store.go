package events

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB is the part of the connection pool that this package uses.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// visible selects the events that a person can see. Every query on events must use it.
// $1 is the ID of the person, or 0 for a guest.
const visible = "e.deleted_at IS NULL AND (NOT e.members_only OR $1::bigint <> 0)"

const selectEvents = `SELECT e.id, e.type, e.title, e.place, e.description, e.starts_on, e.ends_on,
		coalesce(to_char(e.start_time, 'HH24:MI'), ''), e.members_only, e.author_id, a.username,
		(SELECT count(*) FROM event_people p WHERE p.event_id = e.id),
		EXISTS (SELECT FROM event_people p WHERE p.event_id = e.id AND p.user_id = $1)
	FROM events e JOIN users a ON a.id = e.author_id
	WHERE ` + visible

// findEvent returns pgx.ErrNoRows if the person cannot see the event.
func findEvent(ctx context.Context, db DB, userID, id int64) (Event, error) {
	rows, err := db.Query(ctx, selectEvents+" AND e.id = $2", userID, id)
	if err != nil {
		return Event{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Event])
}

// listPeople returns the nicknames of the people who go. Do not show them to a guest.
func listPeople(ctx context.Context, db DB, eventID int64) ([]string, error) {
	rows, err := db.Query(ctx, `SELECT u.username FROM event_people p JOIN users u ON u.id = p.user_id
		WHERE p.event_id = $1 ORDER BY p.joined_at, u.id`, eventID)
	if err != nil {
		return nil, fmt.Errorf("select people: %w", err)
	}
	people, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read people: %w", err)
	}
	return people, nil
}

// insertEvent also adds the author to the people who go.
func insertEvent(ctx context.Context, db DB, authorID int64, e Event) (int64, error) {
	var id int64
	err := db.QueryRow(ctx, `WITH e AS (
			INSERT INTO events (author_id, type, title, place, description, starts_on, ends_on, start_time, members_only)
			VALUES ($1, $2, $3, $4, $5, $6, $7, nullif($8::text, '')::time, $9)
			RETURNING id, author_id
		)
		INSERT INTO event_people (event_id, user_id) SELECT id, author_id FROM e RETURNING event_id`,
		authorID, e.Type, e.Title, e.Place, e.Description, e.FirstDay, e.LastDay, e.StartTime, e.MembersOnly).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert event: %w", err)
	}
	return id, nil
}
