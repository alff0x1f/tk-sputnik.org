// Package wordpress copies the articles of the old club site from MySQL and imports the copy into the tables of the site.
package wordpress

import (
	"context"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/mysql"
)

// Schema is the PostgreSQL schema of the raw copy.
const Schema = "wordpress"

const copiedPosts = "(post_type IN ('post', 'page') AND post_status = 'publish' OR post_type = 'attachment')"

// copiedTables has all columns that the copy takes. Passwords, keys, sessions and IP addresses are not here,
// and a new column in the source cannot come into the copy.
var copiedTables = []struct {
	name, key, condition string
	columns              []mysql.Column
}{
	{"posts", "id", copiedPosts, []mysql.Column{{Name: "id", Type: "bigint"}, {Name: "post_author", Type: "bigint"},
		{Name: "post_date_gmt", Type: "timestamp"}, {Name: "post_modified_gmt", Type: "timestamp"}, {Name: "post_type", Type: "text"},
		{Name: "post_name", Type: "text"}, {Name: "post_title", Type: "text"}, {Name: "post_content", Type: "text"},
		{Name: "post_excerpt", Type: "text"}, {Name: "post_parent", Type: "bigint"}, {Name: "menu_order", Type: "bigint"},
		{Name: "post_mime_type", Type: "text"}, {Name: "guid", Type: "text"}}},
	{"comments", "comment_id", "comment_approved = '1'", []mysql.Column{{Name: "comment_id", Type: "bigint"}, {Name: "comment_post_id", Type: "bigint"},
		{Name: "comment_author", Type: "text"}, {Name: "comment_author_email", Type: "text"}, {Name: "comment_date_gmt", Type: "timestamp"},
		{Name: "comment_content", Type: "text"}, {Name: "comment_parent", Type: "bigint"}, {Name: "user_id", Type: "bigint"}}},
	{"users", "id", "", []mysql.Column{{Name: "id", Type: "bigint"}, {Name: "user_login", Type: "text"}, {Name: "user_email", Type: "text"},
		{Name: "user_registered", Type: "timestamp"}, {Name: "display_name", Type: "text"}}},
	{"terms", "term_id", "", []mysql.Column{{Name: "term_id", Type: "bigint"}, {Name: "name", Type: "text"}, {Name: "slug", Type: "text"}}},
	{"term_taxonomy", "term_taxonomy_id", "taxonomy IN ('category', 'post_tag')", []mysql.Column{{Name: "term_taxonomy_id", Type: "bigint"},
		{Name: "term_id", Type: "bigint"}, {Name: "taxonomy", Type: "text"}, {Name: "parent", Type: "bigint"}}},
	{"term_relationships", "object_id, term_taxonomy_id", "object_id IN (SELECT id FROM wp_posts WHERE " + copiedPosts + ")",
		[]mysql.Column{{Name: "object_id", Type: "bigint"}, {Name: "term_taxonomy_id", Type: "bigint"}}},
	{"postmeta", "meta_id", "meta_key IN ('_wp_attached_file', '_wp_attachment_image_alt', '_thumbnail_id', 'siiimple_video', '_wp_old_slug')" +
		" AND post_id IN (SELECT id FROM wp_posts WHERE " + copiedPosts + ")",
		[]mysql.Column{{Name: "meta_id", Type: "bigint"}, {Name: "post_id", Type: "bigint"}, {Name: "meta_key", Type: "text"}, {Name: "meta_value", Type: "text"}}},
}

// Copy makes the raw copy in the schema, or replaces it. If it fails, the older copy stays.
// The table «files» is not a part of the source, so it always stays.
func Copy(ctx context.Context, pool *pgxpool.Pool, schema string, source mysql.Source, log io.Writer) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+pgx.Identifier{schema}.Sanitize()+
			"; CREATE TABLE IF NOT EXISTS "+pgx.Identifier{schema, "files"}.Sanitize()+" (address text PRIMARY KEY, name text NOT NULL)")
		if err != nil {
			return fmt.Errorf("create schema: %w", err)
		}
		for _, table := range copiedTables {
			target := pgx.Identifier{schema, table.name}
			if _, err := tx.Exec(ctx, "DROP TABLE IF EXISTS "+target.Sanitize()); err != nil {
				return fmt.Errorf("drop %s: %w", table.name, err)
			}
			count, err := mysql.Copy(ctx, tx, source, mysql.Table{Source: "wp_" + table.name, Target: target,
				Columns: table.columns, Key: table.key, Condition: table.condition})
			if err != nil {
				return fmt.Errorf("copy %s: %w", table.name, err)
			}
			if _, err := fmt.Fprintf(log, "%s: %d\n", table.name, count); err != nil {
				return err
			}
		}
		return nil
	})
}
