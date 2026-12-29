package db_test

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/db"
)

func exec(t *testing.T, pool *pgxpool.Pool, query string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

// apply runs only the given migrations on an empty database.
func apply(t *testing.T, pool *pgxpool.Pool, files ...string) {
	t.Helper()
	exec(t, pool, "CREATE TABLE schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())")
	for _, file := range files {
		name := "migrations/" + file
		query, err := os.ReadFile(name) //nolint:gosec // the names come from the tests
		if err != nil {
			t.Fatal(err)
		}
		exec(t, pool, string(query))
		exec(t, pool, "INSERT INTO schema_migrations (name) VALUES ($1)", name)
	}
}

func TestOldestUserBecomesOwner(t *testing.T) {
	pool := apptest.OpenEmptyDB(t)
	apply(t, pool, "001_users.sql")
	exec(t, pool, "INSERT INTO users (username, password_hash) VALUES ('first', ''), ('second', ''), ('third', '')")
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

func TestChannelsMigration(t *testing.T) {
	pool := apptest.OpenEmptyDB(t)
	apply(t, pool, "001_users.sql", "002_roles.sql", "003_events.sql")
	exec(t, pool, "INSERT INTO users (username, password_hash) VALUES ('first', '')")
	exec(t, pool, `INSERT INTO events (author_id, type, title, place, description, starts_on, ends_on, members_only)
		SELECT id, 'hike', 'Таганай', 'Вокзал', '', '2027-01-01', '2027-01-02', false FROM users`)
	if err := db.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var channels, events int
	if err := pool.QueryRow(t.Context(), "SELECT (SELECT count(*) FROM channels), (SELECT count(*) FROM events)").
		Scan(&channels, &events); err != nil {
		t.Fatal(err)
	}
	if channels != 0 || events != 1 {
		t.Errorf("%d channels, %d events", channels, events)
	}

	exec(t, pool, `INSERT INTO channels (name, description, position, audience)
		VALUES ('Походы', '', 1, 'all'), ('Снаряжение', '', 2, 'members')`)
	exec(t, pool, "INSERT INTO groups (name) VALUES ('Инструкторы')")
	for name, query := range map[string]string{
		"a group audience without a group": "UPDATE channels SET audience = 'group' WHERE position = 1",
		"a group with another audience":    "UPDATE channels SET group_id = (SELECT id FROM groups) WHERE position = 1",
		"an unknown audience":              "UPDATE channels SET audience = 'guests' WHERE position = 1",
		"a repeated channel":               "INSERT INTO channels (name, description, position, audience) VALUES ('пОХОДЫ', '', 3, 'all')",
		"a repeated position":              "UPDATE channels SET position = 2 WHERE position = 1",
		"a repeated group":                 "INSERT INTO groups (name) VALUES ('иНСТРУКТОРЫ')",
	} {
		if _, err := pool.Exec(t.Context(), query); err == nil {
			t.Errorf("the database accepted %s", name)
		}
	}
}

func TestDefaultChannelsMigration(t *testing.T) {
	pool := apptest.OpenEmptyDB(t)
	apply(t, pool, "001_users.sql", "002_roles.sql", "003_events.sql", "004_channels.sql", "005_topics.sql", "006_phpbb.sql", "007_post_excerpts.sql")
	exec(t, pool, "INSERT INTO users (username, password_hash) VALUES ('first', ''), ('second', '')")
	exec(t, pool, `INSERT INTO channels (name, description, position, audience)
		VALUES ('Походы', '', 1, 'all'), ('Снаряжение', '', 2, 'members')`)
	exec(t, pool, "INSERT INTO channel_menu_removals (user_id, channel_id) VALUES (1, 2), (2, 1)")
	if err := db.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	exec(t, pool, "UPDATE users SET id = 50 WHERE id = 1")
	exec(t, pool, "UPDATE channels SET id = 70 WHERE id = 2")
	var choices string
	var defaults int
	if err := pool.QueryRow(t.Context(), `SELECT
		(SELECT string_agg(concat_ws(' ', user_id, channel_id, in_menu), ', ' ORDER BY user_id) FROM channel_menu_choices),
		(SELECT count(*) FROM channels WHERE in_menu)`).Scan(&choices, &defaults); err != nil {
		t.Fatal(err)
	}
	if choices != "2 1 f, 50 70 f" || defaults != 0 {
		t.Errorf("choices %q, %d channels in the menu by default", choices, defaults)
	}
	if _, err := pool.Exec(t.Context(), "INSERT INTO channel_menu_choices VALUES (2, 1, true)"); err == nil {
		t.Error("the database accepted two choices of one member for one channel")
	}
}

// The import from the old forum changes the IDs of users and channels.
func TestReferencesFollowID(t *testing.T) {
	pool, _ := apptest.Start(t)
	var broken string
	if err := pool.QueryRow(t.Context(), `SELECT coalesce(string_agg(conname, ', '), '') FROM pg_constraint
		WHERE contype = 'f' AND confupdtype <> 'c' AND confrelid IN ('users'::regclass, 'channels'::regclass)`).Scan(&broken); err != nil {
		t.Fatal(err)
	}
	if broken != "" {
		t.Errorf("add ON UPDATE CASCADE to %s", broken)
	}
}
