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
)

const (
	// Each visit extends the session, so it ends only after a year without visits.
	// Chrome limits the cookie lifetime to 400 days.
	sessionLifetime = 365 * 24 * time.Hour
	// Renewal once a day avoids a database write for each page.
	renewInterval   = 24 * time.Hour
	uniqueViolation = "23505"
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

type User struct {
	ID       int64
	Username string
}

func createUser(ctx context.Context, db DB, username, password string) (int64, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return 0, err
	}
	var id int64
	err = db.QueryRow(ctx, "INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING id", username, hash).Scan(&id)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
		return 0, errUsernameTaken
	}
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}
	return id, nil
}

func verifyUser(ctx context.Context, db DB, username, password string) (int64, error) {
	var id int64
	hash := dummyHash
	err := db.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE lower(username) = lower($1)", username).Scan(&id, &hash)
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

func sessionUser(ctx context.Context, db DB, token string) (user User, expiresAt time.Time, err error) {
	err = db.QueryRow(ctx, `SELECT u.id, u.username, s.expires_at FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, hashToken(token)).Scan(&user.ID, &user.Username, &expiresAt)
	return user, expiresAt, err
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
