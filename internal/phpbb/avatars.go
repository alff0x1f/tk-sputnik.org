package phpbb

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/alff0x1f/tk-sputnik.org/internal/avatars"
)

// copyAvatars puts the image files into the raw copy. The name of a file is the ID of the user.
func copyAvatars(ctx context.Context, tx pgx.Tx, schema string, files fs.FS) (int64, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return 0, err
	}
	names := map[string][]string{}
	for _, entry := range entries {
		if !entry.IsDir() {
			id := strings.TrimSuffix(entry.Name(), path.Ext(entry.Name()))
			names[id] = append(names[id], entry.Name())
		}
	}
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := tx.Exec(ctx, "CREATE TABLE "+quoted+".avatars (user_id bigint PRIMARY KEY, image bytea NOT NULL)"); err != nil {
		return 0, fmt.Errorf("create table: %w", err)
	}
	rows, err := tx.Query(ctx, "SELECT user_id, user_avatar FROM "+quoted+".users WHERE user_avatar_type > 0 ORDER BY user_id")
	if err != nil {
		return 0, err
	}
	var images [][]any
	var id int64
	var source string
	if _, err := pgx.ForEachRow(rows, []any{&id, &source}, func() error {
		name := avatarFile(names[fmt.Sprint(id)], source)
		if name == "" {
			return nil
		}
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		images = append(images, []any{id, content})
		return nil
	}); err != nil {
		return 0, err
	}
	return tx.CopyFrom(ctx, pgx.Identifier{schema, "avatars"}, []string{"user_id", "image"}, pgx.CopyFromRows(images))
}

// avatarFile prefers the extension from the database, because a user can also have the file of an earlier avatar.
func avatarFile(names []string, source string) string {
	for _, name := range names {
		if strings.EqualFold(path.Ext(name), path.Ext(source)) {
			return name
		}
	}
	if len(names) > 0 {
		return names[0]
	}
	return ""
}

// importAvatars gives images only to the users without one, so a later import does not replace a newer avatar.
// It writes a lost file again. If the import fails, the new files stay, and the next import uses them.
func (im *importer) importAvatars(ctx context.Context) error {
	rows, err := im.tx.Query(ctx, "SELECT phpbb_id, coalesce(avatar, '') FROM users WHERE phpbb_id IS NOT NULL")
	if err != nil {
		return err
	}
	current := map[int64]string{}
	var id int64
	var file string
	if _, err := pgx.ForEachRow(rows, []any{&id, &file}, func() error {
		current[id] = file
		return nil
	}); err != nil {
		return err
	}
	for _, u := range im.data.users {
		if !u.hasAvatar {
			continue
		}
		name, err := avatars.Name(u.avatar)
		if err != nil {
			im.report.lostAvatars = append(im.report.lostAvatars, u.id)
			continue
		}
		if !im.Trial && (current[u.id] == "" || current[u.id] == name) {
			if err := avatars.Save(im.MediaDir, name, u.avatar); err != nil {
				return fmt.Errorf("save the avatar of the user %d: %w", u.id, err)
			}
		}
		if current[u.id] != "" {
			im.report.avatars.unchanged++
			continue
		}
		if _, err := im.tx.Exec(ctx, "UPDATE users SET avatar = $2 WHERE phpbb_id = $1", u.id, name); err != nil {
			return fmt.Errorf("set the avatar of the user %d: %w", u.id, err)
		}
		im.report.avatars.added++
	}
	return nil
}
