package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

const (
	// Each visit extends the session, so it ends only after a year without visits.
	// Chrome limits the cookie lifetime to 400 days.
	sessionLifetime = 365 * 24 * time.Hour
	// Renewal once a day avoids a database write for each page.
	renewInterval   = 24 * time.Hour
	uniqueViolation = "23505"
	usernameIndex   = "users_username_key"
	ownerIndex      = "users_owner_key"
)

var (
	errUsernameTaken    = errors.New("username is taken")
	errWrongCredentials = errors.New("wrong username or password")
)

// DB is the part of the connection pool that this package uses.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type User struct {
	ID        int64
	Username  string
	Role      Role
	CreatedAt time.Time
	// Avatar is the file name of the image. It can be empty.
	Avatar string
}

var roleNames = map[Role]string{
	RoleOwner:  "Владелец",
	RoleAdmin:  "Админ",
	RoleMember: "Участник",
}

// Name returns the role as people see it.
func (r Role) Name() string { return roleNames[r] }

// IsAdmin tells if the user can open the admin section. The owner can too.
func (u User) IsAdmin() bool { return u.Role == RoleOwner || u.Role == RoleAdmin }

type session struct {
	user         User
	expiresAt    time.Time
	visitedToday bool
}

// insertUser makes the first user the owner.
const insertUser = `INSERT INTO users (username, password_hash, role)
	VALUES ($1, $2, CASE WHEN EXISTS (SELECT FROM users) THEN 'member' ELSE 'owner' END) RETURNING id`

func createUser(ctx context.Context, db DB, username, password string) (int64, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return 0, err
	}
	var id int64
	err = db.QueryRow(ctx, insertUser, username, hash).Scan(&id)
	if violates(err, ownerIndex) {
		// Another first user registered at the same moment. The second query sees them.
		err = db.QueryRow(ctx, insertUser, username, hash).Scan(&id)
	}
	if violates(err, usernameIndex) {
		return 0, errUsernameTaken
	}
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}
	return id, nil
}

func violates(err error, index string) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == uniqueViolation && pgErr.ConstraintName == index
}

func verifyUser(ctx context.Context, db DB, username, password string) (int64, error) {
	var id int64
	hash := dummyHash
	// An author from the old forum has no password. For the login form, such a user does not exist.
	err := db.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE lower(username) = lower($1) AND password_hash IS NOT NULL",
		username).Scan(&id, &hash)
	unknown := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !unknown {
		return 0, fmt.Errorf("select user: %w", err)
	}
	ok, err := checkPassword(hash, password)
	if err != nil {
		return 0, err
	}
	if unknown || !ok {
		return 0, errWrongCredentials
	}
	return id, nil
}

// createSession returns the token for the cookie. The database keeps only its hash.
func createSession(ctx context.Context, db DB, userID int64) (string, error) {
	if _, err := db.Exec(ctx, "DELETE FROM sessions WHERE expires_at <= now()"); err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}
	token := rand.Text()
	_, err := db.Exec(ctx, "INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)",
		hashToken(token), userID, time.Now().Add(sessionLifetime))
	if err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return token, nil
}

func loadSession(ctx context.Context, db DB, token string) (s session, err error) {
	err = db.QueryRow(ctx, `SELECT u.id, u.username, u.role, u.created_at, coalesce(u.avatar, ''), s.expires_at, coalesce(u.visited_on >= $2::date, false)
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, hashToken(token), clubtime.Now()).
		Scan(&s.user.ID, &s.user.Username, &s.user.Role, &s.user.CreatedAt, &s.user.Avatar, &s.expiresAt, &s.visitedToday)
	return s, err
}

func recordVisit(ctx context.Context, db DB, userID int64) error {
	_, err := db.Exec(ctx, `UPDATE users SET visited_on = $2::date
		WHERE id = $1 AND (visited_on IS NULL OR visited_on < $2::date)`, userID, clubtime.Now())
	return err
}

func renewSession(ctx context.Context, db DB, token string) error {
	_, err := db.Exec(ctx, "UPDATE sessions SET expires_at = $2 WHERE token_hash = $1",
		hashToken(token), time.Now().Add(sessionLifetime))
	return err
}

func deleteSession(ctx context.Context, db DB, token string) error {
	_, err := db.Exec(ctx, "DELETE FROM sessions WHERE token_hash = $1", hashToken(token))
	return err
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
