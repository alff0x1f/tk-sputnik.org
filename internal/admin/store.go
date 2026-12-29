package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/alff0x1f/tk-sputnik.org/internal/auth"
)

const pageSize = 50

// DB is the part of the connection pool that this package uses.
type DB interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type member struct {
	ID        int64
	Username  string
	Role      auth.Role
	CreatedAt time.Time
	// VisitedOn is nil when there was no visit since the site started to record them.
	VisitedOn *time.Time
	// HasPassword is false for an author from the old forum, who cannot log in.
	HasPassword bool
}

// An empty search matches all users. strpos has no special characters, unlike LIKE.
const matchesSearch = " FROM users WHERE strpos(lower(username), lower($1)) > 0"

func countMembers(ctx context.Context, db DB, search string) (int, error) {
	var count int
	if err := db.QueryRow(ctx, "SELECT count(*)"+matchesSearch, search).Scan(&count); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}

func listMembers(ctx context.Context, db DB, search string, page int) ([]member, error) {
	rows, err := db.Query(ctx, "SELECT id, username, role, created_at, visited_on, password_hash IS NOT NULL"+matchesSearch+
		" ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3", search, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}
	members, err := pgx.CollectRows(rows, pgx.RowToStructByPos[member])
	if err != nil {
		return nil, fmt.Errorf("read users: %w", err)
	}
	return members, nil
}

// setRole does nothing for the owner and for an unknown user.
func setRole(ctx context.Context, db DB, id int64, role auth.Role) error {
	_, err := db.Exec(ctx, "UPDATE users SET role = $2 WHERE id = $1 AND role <> $3", id, role, auth.RoleOwner)
	return err
}
