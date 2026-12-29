package events

import (
	"context"
	"fmt"
	"time"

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

const eventOrder = " ORDER BY e.starts_on, e.ends_on DESC, e.start_time NULLS FIRST, e.id"

// Between returns the events that have at least one day in the period. The userID is 0 for a guest.
func Between(ctx context.Context, db DB, userID int64, first, last time.Time) ([]Event, error) {
	return listEvents(ctx, db, " AND e.starts_on <= $3 AND e.ends_on >= $2"+eventOrder, userID, first, last)
}

// Upcoming returns the next events that have not ended. The userID is 0 for a guest.
func Upcoming(ctx context.Context, db DB, userID int64, today time.Time, count int) ([]Event, error) {
	return listEvents(ctx, db, " AND e.ends_on >= $2"+eventOrder+" LIMIT $3", userID, today, count)
}

func listEvents(ctx context.Context, db DB, condition string, args ...any) ([]Event, error) {
	rows, err := db.Query(ctx, selectEvents+condition, args...)
	if err != nil {
		return nil, fmt.Errorf("select events: %w", err)
	}
	events, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Event])
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}
	return events, nil
}

// findEvent returns pgx.ErrNoRows if the person cannot see the event.
func findEvent(ctx context.Context, db DB, userID, id int64) (Event, error) {
	rows, err := db.Query(ctx, selectEvents+" AND e.id = $2", userID, id)
	if err != nil {
		return Event{}, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Event])
}

// person has the fields in the order of the columns in listPeople.
type person struct{ Username, Avatar string }

// listPeople returns the people who go. Do not show them to a guest.
func listPeople(ctx context.Context, db DB, eventID int64) ([]person, error) {
	rows, err := db.Query(ctx, `SELECT u.username, coalesce(u.avatar, '') FROM event_people p JOIN users u ON u.id = p.user_id
		WHERE p.event_id = $1 ORDER BY p.joined_at, u.id`, eventID)
	if err != nil {
		return nil, fmt.Errorf("select people: %w", err)
	}
	people, err := pgx.CollectRows(rows, pgx.RowToStructByPos[person])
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

// updateEvent does not check who can edit. It returns false if the event is not visible any more.
func updateEvent(ctx context.Context, db DB, userID int64, e Event) (bool, error) {
	tag, err := db.Exec(ctx, `UPDATE events e SET type = $3, title = $4, place = $5, description = $6,
			starts_on = $7, ends_on = $8, start_time = nullif($9::text, '')::time, members_only = $10
		WHERE `+visible+" AND e.id = $2",
		userID, e.ID, e.Type, e.Title, e.Place, e.Description, e.FirstDay, e.LastDay, e.StartTime, e.MembersOnly)
	if err != nil {
		return false, fmt.Errorf("update event: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// deleteEvent hides the event from all people. It does not check who can delete.
func deleteEvent(ctx context.Context, db DB, userID, id int64) (bool, error) {
	tag, err := db.Exec(ctx, "UPDATE events e SET deleted_at = now() WHERE "+visible+" AND e.id = $2", userID, id)
	if err != nil {
		return false, fmt.Errorf("delete event: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func addPerson(ctx context.Context, db DB, userID, id int64, today time.Time) error {
	_, err := db.Exec(ctx, `INSERT INTO event_people (event_id, user_id)
		SELECT e.id, $1 FROM events e WHERE `+visible+` AND e.id = $2 AND e.ends_on >= $3
		ON CONFLICT DO NOTHING`, userID, id, today)
	if err != nil {
		return fmt.Errorf("add person: %w", err)
	}
	return nil
}

func removePerson(ctx context.Context, db DB, userID, id int64, today time.Time) error {
	_, err := db.Exec(ctx, `DELETE FROM event_people p USING events e
		WHERE p.event_id = e.id AND p.user_id = $1 AND `+visible+` AND e.id = $2 AND e.ends_on >= $3`, userID, id, today)
	if err != nil {
		return fmt.Errorf("remove person: %w", err)
	}
	return nil
}
