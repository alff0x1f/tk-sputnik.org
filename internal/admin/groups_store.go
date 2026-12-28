package admin

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	groupNameIndex      = "groups_name_key"
	channelGroupKey     = "channels_group_id_fkey"
	memberGroupKey      = "group_members_group_id_fkey"
)

var (
	errAudienceChanged = errors.New("the audience changed")
	errNameTaken       = errors.New("name is taken")
	errUnknownUser     = errors.New("unknown user")
	errUnknownGroup    = errors.New("unknown group")
	errGroupInUse      = errors.New("a channel uses the group")
)

type group struct {
	ID    int64
	Name  string
	Count int
}

type groupMember struct {
	ID       int64
	Username string
}

func violates(err error, code, constraint string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == code && pgErr.ConstraintName == constraint
}

const selectGroups = "SELECT g.id, g.name, (SELECT count(*) FROM group_members m WHERE m.group_id = g.id) FROM groups g"

func listGroups(ctx context.Context, db DB) ([]group, error) {
	rows, err := db.Query(ctx, selectGroups+" ORDER BY lower(g.name), g.id")
	if err != nil {
		return nil, fmt.Errorf("select groups: %w", err)
	}
	groups, err := pgx.CollectRows(rows, pgx.RowToStructByPos[group])
	if err != nil {
		return nil, fmt.Errorf("read groups: %w", err)
	}
	return groups, nil
}

// findGroup returns pgx.ErrNoRows for an unknown group.
func findGroup(ctx context.Context, db DB, id int64) (g group, err error) {
	err = db.QueryRow(ctx, selectGroups+" WHERE g.id = $1", id).Scan(&g.ID, &g.Name, &g.Count)
	return g, err
}

func listGroupMembers(ctx context.Context, db DB, id int64) ([]groupMember, error) {
	rows, err := db.Query(ctx, `SELECT u.id, u.username FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = $1 ORDER BY lower(u.username)`, id)
	if err != nil {
		return nil, fmt.Errorf("select group members: %w", err)
	}
	members, err := pgx.CollectRows(rows, pgx.RowToStructByPos[groupMember])
	if err != nil {
		return nil, fmt.Errorf("read group members: %w", err)
	}
	return members, nil
}

// listGroupChannels returns the names of all channels of the group, hidden ones included.
func listGroupChannels(ctx context.Context, db DB, id int64) ([]string, error) {
	rows, err := db.Query(ctx, "SELECT name FROM channels WHERE group_id = $1 ORDER BY position", id)
	if err != nil {
		return nil, fmt.Errorf("select group channels: %w", err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read group channels: %w", err)
	}
	return names, nil
}

func insertGroup(ctx context.Context, db DB, name string) (int64, error) {
	var id int64
	err := db.QueryRow(ctx, "INSERT INTO groups (name) VALUES ($1) RETURNING id", name).Scan(&id)
	if violates(err, uniqueViolation, groupNameIndex) {
		return 0, errNameTaken
	}
	if err != nil {
		return 0, fmt.Errorf("insert group: %w", err)
	}
	return id, nil
}

// renameGroup returns pgx.ErrNoRows for an unknown group.
func renameGroup(ctx context.Context, db DB, id int64, name string) error {
	tag, err := db.Exec(ctx, "UPDATE groups SET name = $2 WHERE id = $1", id, name)
	switch {
	case violates(err, uniqueViolation, groupNameIndex):
		return errNameTaken
	case err != nil:
		return fmt.Errorf("rename group: %w", err)
	case tag.RowsAffected() == 0:
		return pgx.ErrNoRows
	}
	return nil
}

// deleteGroup does nothing for an unknown group.
func deleteGroup(ctx context.Context, db DB, id int64) error {
	_, err := db.Exec(ctx, "DELETE FROM groups WHERE id = $1", id)
	if violates(err, foreignKeyViolation, channelGroupKey) {
		return errGroupInUse
	}
	if err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	return nil
}

// addGroupMember returns pgx.ErrNoRows for an unknown group.
func addGroupMember(ctx context.Context, db DB, id int64, username string) error {
	var userID int64
	err := db.QueryRow(ctx, "SELECT id FROM users WHERE lower(username) = lower($1)", username).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errUnknownUser
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	_, err = db.Exec(ctx, "INSERT INTO group_members (group_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", id, userID)
	if violates(err, foreignKeyViolation, memberGroupKey) {
		return pgx.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("add group member: %w", err)
	}
	return nil
}

func removeGroupMember(ctx context.Context, db DB, id, userID int64) error {
	if _, err := db.Exec(ctx, "DELETE FROM group_members WHERE group_id = $1 AND user_id = $2", id, userID); err != nil {
		return fmt.Errorf("remove group member: %w", err)
	}
	return nil
}
