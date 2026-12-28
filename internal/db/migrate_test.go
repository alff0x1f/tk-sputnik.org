package db_test

import (
	"os"
	"testing"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
)

func TestOldestUserBecomesOwner(t *testing.T) {
	pool := apptest.OpenEmptyDB(t)
	const first = "migrations/001_users.sql"
	schema, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		string(schema),
		"CREATE TABLE schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())",
		"INSERT INTO schema_migrations (name) VALUES ('" + first + "')",
		"INSERT INTO users (username, password_hash) VALUES ('first', ''), ('second', ''), ('third', '')",
	} {
		if _, err := pool.Exec(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var roles string
	if err := pool.QueryRow(t.Context(), "SELECT string_agg(role, ' ' ORDER BY id) FROM users").Scan(&roles); err != nil {
		t.Fatal(err)
	}
	if roles != "owner member member" {
		t.Errorf("roles %q", roles)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE users SET role = 'owner'"); err == nil {
		t.Error("the database accepted several owners")
	}
}
