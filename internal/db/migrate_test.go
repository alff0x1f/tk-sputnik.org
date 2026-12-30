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

// lastPosts returns the ID and the date of the last post of each topic. A minus is an empty field.
func lastPosts(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var result string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(concat_ws(' ', id, coalesce(last_post_id::text, '-'),
		coalesce((last_post_at AT TIME ZONE 'UTC')::date::text, '-')), ', ' ORDER BY id) FROM topics`).Scan(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestLastPosts(t *testing.T) {
	pool := apptest.OpenEmptyDB(t)
	apply(t, pool, "001_users.sql", "002_roles.sql", "003_events.sql", "004_channels.sql", "005_topics.sql", "006_phpbb.sql",
		"007_post_excerpts.sql", "008_default_channels.sql", "009_avatars.sql", "010_articles.sql", "011_large_covers.sql")
	exec(t, pool, "INSERT INTO channels (name, description, position, audience) VALUES ('Походы', '', 1, 'all')")
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) VALUES (1, 1, 'а'), (2, 1, 'б'), (3, 1, 'в')")
	const insert = "INSERT INTO posts (id, topic_id, guest_name, html, source, created_at) VALUES "
	exec(t, pool, insert+"(10, 1, '', '', '', '2020-01-01'), (11, 1, '', '', '', '2010-01-01'), (12, 2, '', '', '', '2015-01-01')")
	if err := db.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	if got, want := lastPosts(t, pool), "1 11 2010-01-01, 2 12 2015-01-01, 3 - -"; got != want {
		t.Errorf("after the migration: %q, want %q", got, want)
	}

	for _, step := range []struct{ name, query, want string }{
		{
			"insert of many posts",
			insert + "(22, 3, '', '', '', '2011-01-01'), (20, 2, '', '', '', '2012-01-01'), (21, 3, '', '', '', '2019-01-01'), (5, 1, '', '', '', '2021-01-01')",
			"1 11 2010-01-01, 2 20 2012-01-01, 3 22 2011-01-01",
		},
		{"date change", "UPDATE posts SET created_at = '2013-01-01' WHERE id IN (10, 11)", "1 11 2013-01-01, 2 20 2012-01-01, 3 22 2011-01-01"},
		{"move to a different topic", "UPDATE posts SET topic_id = 1 WHERE id = 22", "1 22 2011-01-01, 2 20 2012-01-01, 3 21 2019-01-01"},
		{"move of the only post", "UPDATE posts SET topic_id = 2 WHERE id = 21", "1 22 2011-01-01, 2 21 2019-01-01, 3 - -"},
		{"change of an ID", "UPDATE posts SET id = 30 WHERE id = 10", "1 30 2013-01-01, 2 21 2019-01-01, 3 - -"},
		{"delete of the last posts", "DELETE FROM posts WHERE id IN (30, 21)", "1 22 2011-01-01, 2 20 2012-01-01, 3 - -"},
		{"delete that finds nothing", "DELETE FROM posts WHERE id = 99", "1 22 2011-01-01, 2 20 2012-01-01, 3 - -"},
		{"delete of all posts", "DELETE FROM posts", "1 - -, 2 - -, 3 - -"},
	} {
		exec(t, pool, step.query)
		if got := lastPosts(t, pool); got != step.want {
			t.Errorf("%s: %q, want %q", step.name, got, step.want)
		}
	}
}

// The transaction with the lower ID ends last and must not hide the higher one.
func TestLastPostsOfTwoTransactions(t *testing.T) {
	pool, _ := apptest.Start(t)
	exec(t, pool, "INSERT INTO channels (name, description, position, audience) VALUES ('Походы', '', 1, 'all')")
	exec(t, pool, "INSERT INTO topics (id, channel_id, title) VALUES (1, 1, 'а')")
	const insert = "INSERT INTO posts (id, topic_id, guest_name, html, source, created_at) VALUES ($1, 1, '', '', '', '2020-01-01')"
	first, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = first.Rollback(t.Context()) }()
	if _, err := first.Exec(t.Context(), insert, 2); err != nil {
		t.Fatal(err)
	}
	second, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Release()
	done := make(chan error, 1)
	go func() {
		_, err := second.Exec(t.Context(), insert, 1)
		done <- err
	}()
	for waits := false; !waits; {
		select {
		case err := <-done:
			t.Fatalf("the second insert did not wait: %v", err)
		default:
		}
		if err := pool.QueryRow(t.Context(), "SELECT cardinality(pg_blocking_pids($1)) > 0", second.Conn().PgConn().PID()).Scan(&waits); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got, want := lastPosts(t, pool), "1 2 2020-01-01"; got != want {
		t.Errorf("last post %q, want %q", got, want)
	}
}
