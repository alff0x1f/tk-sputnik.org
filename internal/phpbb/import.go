package phpbb

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/excerpt"
)

// ImportLock is an arbitrary key. It stops two imports into the same schema from running at the same time.
const ImportLock = 7305128

// closedForums were not open to all people: «Орг», «Приват», «Снежинка», «#1000velov», «Велодетство».
var closedForums = []int64{19, 25, 32, 33, 35}

var errTrial = errors.New("trial")

// Options are the places of the import. FilesDir has the attachments of the old forum, and ImagesDir has the pictures
// from other servers. A trial writes no files into MediaDir.
type Options struct {
	Schema, FilesDir, ImagesDir, MediaDir string
	Trial                                 bool
}

type importer struct {
	Options
	tx     pgx.Tx
	data   *forumData
	report *Report
	// first is true if there was no import before. Only then the importer looks at names and changes IDs.
	first bool
	// channels has the IDs of the old forums as keys.
	channels map[int64]int64
	// pictures has the addresses on other servers as keys.
	pictures map[string]Attachment
}

// Import moves the raw copy into the tables of the site in one transaction. A trial does the same, but saves nothing.
func Import(ctx context.Context, pool *pgxpool.Pool, options Options) (*Report, error) {
	report := newReport()
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		im := importer{Options: options, tx: tx, report: report}
		if err := im.run(ctx); err != nil {
			return err
		}
		if options.Trial {
			return errTrial
		}
		return nil
	})
	if err != nil && !errors.Is(err, errTrial) {
		return nil, err
	}
	return report, nil
}

// run takes the locks that stop the site as late as possible. The files need some minutes, so they are ready before.
func (im *importer) run(ctx context.Context) error {
	if err := im.check(ctx); err != nil {
		return err
	}
	var err error
	if im.data, err = read(ctx, im.tx, im.Schema, im.report); err != nil {
		return err
	}
	for _, step := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"save attachments", im.saveAttachments},
		{"save pictures", im.savePictures},
		{"import channels", im.importChannels},
		{"convert posts", im.loadPosts},
		{"import users", im.importUsers},
		{"import avatars", im.importAvatars},
		{"import topics", im.importTopics},
		{"import posts", im.importPosts},
	} {
		if err := step.run(ctx); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}

func (im *importer) check(ctx context.Context) error {
	var free, hasTables bool
	err := im.tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1, hashtext(current_schema())), to_regclass('phpbb_forums') IS NOT NULL",
		ImportLock).Scan(&free, &hasTables)
	switch {
	case err != nil:
		return fmt.Errorf("check the database: %w", err)
	case !free:
		return errors.New("другой импорт ещё идёт")
	}
	if err := checkCopy(ctx, im.tx, im.Schema); err != nil {
		return err
	}
	if !hasTables {
		return errors.New("в базе нет таблиц для импорта: сначала запустите сайт этой версии")
	}
	var hasOwner bool
	if err := im.tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM users WHERE role = 'owner'), NOT EXISTS (SELECT FROM phpbb_forums)").
		Scan(&hasOwner, &im.first); err != nil {
		return fmt.Errorf("find the owner: %w", err)
	}
	if !hasOwner {
		return errors.New("на сайте нет владельца: сначала зарегистрируйте его аккаунт, иначе владельцем станет случайный человек")
	}
	// Without the files, the import would replace all photos in the posts with text.
	if info, err := os.Stat(im.FilesDir); err != nil || !info.IsDir() {
		return fmt.Errorf("нет папки «%s» с вложениями старого форума: укажите её флагом -files", im.FilesDir)
	}
	return im.checkPictures(ctx)
}

func (im *importer) importChannels(ctx context.Context) error {
	// The site can read the channels, but nobody can change them now.
	if _, err := im.tx.Exec(ctx, "LOCK TABLE channels IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}
	if err := ReserveIDs(ctx, im.tx, "channels", im.data.maxForum); err != nil {
		return err
	}
	rows, err := im.tx.Query(ctx, "SELECT phpbb_id, channel_id FROM phpbb_forums")
	if err != nil {
		return err
	}
	im.channels = map[int64]int64{}
	var forumID, channelID int64
	if _, err := pgx.ForEachRow(rows, []any{&forumID, &channelID}, func() error {
		im.channels[forumID] = channelID
		return nil
	}); err != nil {
		return err
	}
	if im.first {
		if err := im.useChannels(ctx); err != nil {
			return err
		}
	}
	for _, f := range im.data.forums {
		if im.channels[f.id] != 0 {
			im.report.channels.unchanged++
			continue
		}
		if _, err := im.tx.Exec(ctx, `INSERT INTO channels (id, name, description, audience, hidden_at, position)
			SELECT $1, $2, $3, 'all', CASE WHEN $4 THEN now() END, coalesce(max(position), 0) + 1 FROM channels`,
			f.id, f.name, f.description, slices.Contains(closedForums, f.id)); err != nil {
			return fmt.Errorf("insert channel %d: %w", f.id, err)
		}
		im.channels[f.id] = f.id
		im.report.channels.added++
	}
	for _, id := range slices.Sorted(maps.Keys(im.channels)) {
		if _, err := im.tx.Exec(ctx, "INSERT INTO phpbb_forums (phpbb_id, channel_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", id, im.channels[id]); err != nil {
			return err
		}
	}
	return nil
}

// useChannels connects the forums with the channels that have the same names.
func (im *importer) useChannels(ctx context.Context) error {
	var ids []int64
	var open []string
	newIDs := map[int64]int64{}
	for _, f := range im.data.forums {
		ids = append(ids, f.id)
		var id int64
		var isOpen bool
		err := im.tx.QueryRow(ctx, "SELECT id, hidden_at IS NULL AND audience IN ('all', 'members') FROM channels WHERE lower(name) = lower($1)", f.name).
			Scan(&id, &isOpen)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if isOpen && slices.Contains(closedForums, f.id) {
			open = append(open, "«"+f.name+"»")
		}
		newIDs[id] = f.id
		im.channels[f.id] = f.id
		im.report.usedChannels = append(im.report.usedChannels, account{f.name, id, f.id})
	}
	if len(open) > 0 {
		return fmt.Errorf("на старом форуме это закрытые разделы, а на сайте такие каналы открыты: %s. Скройте их или дайте доступ только группе",
			strings.Join(open, ", "))
	}
	var err error
	im.report.movedChannels, err = im.changeIDs(ctx, "channels", "name", newIDs, ids)
	return err
}

func (im *importer) importUsers(ctx context.Context) error {
	if _, err := im.tx.Exec(ctx, `CREATE TEMP TABLE old_users (id bigint PRIMARY KEY, username text NOT NULL, email text, created_at timestamptz NOT NULL)
		ON COMMIT DROP`); err != nil {
		return err
	}
	if _, err := im.tx.CopyFrom(ctx, pgx.Identifier{"old_users"}, []string{"id", "username", "email", "created_at"},
		pgx.CopyFromSlice(len(im.data.users), func(i int) ([]any, error) {
			u := im.data.users[i]
			return []any{u.id, u.name, u.email, u.registeredAt}, nil
		})); err != nil {
		return err
	}
	// This also stops registration until the end, so no new account can take a nickname. Pages and login work.
	if err := ReserveIDs(ctx, im.tx, "users", im.data.maxID); err != nil {
		return err
	}
	if im.first {
		if err := im.connectUsers(ctx); err != nil {
			return err
		}
	}
	tag, err := im.tx.Exec(ctx, `INSERT INTO users (id, phpbb_id, username, email, created_at)
		SELECT id, id, username, email, created_at FROM old_users o
		WHERE NOT EXISTS (SELECT FROM users WHERE phpbb_id = o.id) ORDER BY id`)
	im.report.users = counts{added: tag.RowsAffected(), updated: int64(len(im.report.connectedUsers))}
	im.report.users.unchanged = int64(len(im.data.users)) - im.report.users.added - im.report.users.updated
	return err
}

// connectUsers turns the accounts with an old nickname into the old authors.
func (im *importer) connectUsers(ctx context.Context) error {
	rows, err := im.tx.Query(ctx, "SELECT o.username, u.id, o.id FROM old_users o JOIN users u ON lower(u.username) = lower(o.username) ORDER BY o.id")
	if err != nil {
		return err
	}
	var a account
	newIDs := map[int64]int64{}
	if _, err := pgx.ForEachRow(rows, []any{&a.name, &a.from, &a.to}, func() error {
		newIDs[a.from] = a.to
		im.report.connectedUsers = append(im.report.connectedUsers, a)
		return nil
	}); err != nil {
		return err
	}
	var ids []int64
	for _, u := range im.data.users {
		ids = append(ids, u.id)
	}
	if im.report.movedUsers, err = im.changeIDs(ctx, "users", "username", newIDs, ids); err != nil {
		return err
	}
	_, err = im.tx.Exec(ctx, `UPDATE users u SET phpbb_id = o.id, username = o.username, email = o.email, created_at = o.created_at
		FROM old_users o WHERE u.id = o.id AND u.id = ANY($1)`, slices.Collect(maps.Values(newIDs)))
	return err
}

// changeIDs gives the necessary IDs to the connected records, and free IDs to the other records that have an old ID.
// It returns the second ones. The references in other tables follow because of ON UPDATE CASCADE.
func (im *importer) changeIDs(ctx context.Context, table, name string, newIDs map[int64]int64, oldIDs []int64) ([]account, error) {
	// A negative ID is only for this moment, because the necessary ID can be busy.
	for from, to := range newIDs {
		if _, err := im.tx.Exec(ctx, "UPDATE "+table+" SET id = $2 WHERE id = $1", from, -to); err != nil {
			return nil, fmt.Errorf("release the ID %d: %w", from, err)
		}
	}
	rows, err := im.tx.Query(ctx, "SELECT "+name+", id FROM "+table+" WHERE id = ANY($1) ORDER BY id", oldIDs)
	if err != nil {
		return nil, err
	}
	var a account
	var moved []account
	if _, err := pgx.ForEachRow(rows, []any{&a.name, &a.from}, func() error {
		moved = append(moved, a)
		return nil
	}); err != nil {
		return nil, err
	}
	for i := range moved {
		if err := im.tx.QueryRow(ctx, "UPDATE "+table+" SET id = nextval(pg_get_serial_sequence($2, 'id')) WHERE id = $1 RETURNING id",
			moved[i].from, table).Scan(&moved[i].to); err != nil {
			return nil, fmt.Errorf("move the ID %d: %w", moved[i].from, err)
		}
	}
	_, err = im.tx.Exec(ctx, "UPDATE "+table+" SET id = -id WHERE id < 0")
	return moved, err
}

// ReserveIDs starts the IDs of new records after the largest old one. ALTER SEQUENCE stops new IDs until the end of
// the transaction, and a trial can cancel it. The function setval does neither.
func ReserveIDs(ctx context.Context, tx pgx.Tx, table string, largest int64) error {
	var sequence string
	if err := tx.QueryRow(ctx, "SELECT pg_get_serial_sequence($1, 'id')", table).Scan(&sequence); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "ALTER SEQUENCE "+sequence+" INCREMENT BY 1"); err != nil {
		return fmt.Errorf("lock %s: %w", sequence, err)
	}
	var next int64
	if err := tx.QueryRow(ctx, "SELECT greatest($1 + 1, last_value + is_called::int, (SELECT max(id) + 1 FROM "+table+")) FROM "+sequence, largest).
		Scan(&next); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, fmt.Sprintf("ALTER SEQUENCE %s RESTART WITH %d", sequence, next))
	return err
}

// loadPosts converts the posts and puts them into a temporary table, which does not stop the site.
func (im *importer) loadPosts(ctx context.Context) error {
	if _, err := im.tx.Exec(ctx, `CREATE TEMP TABLE old_posts (id bigint PRIMARY KEY, topic_id bigint NOT NULL, author_id bigint, guest_name text,
		html text NOT NULL, excerpt text NOT NULL, created_at timestamptz NOT NULL) ON COMMIT DROP`); err != nil {
		return err
	}
	resolve := im.data.resolve(im.channels)
	_, err := im.tx.CopyFrom(ctx, pgx.Identifier{"old_posts"}, []string{"id", "topic_id", "author_id", "guest_name", "html", "excerpt", "created_at"},
		pgx.CopyFromSlice(len(im.data.posts), func(i int) ([]any, error) {
			p := im.data.posts[i]
			p.text.Pictures = im.pictures
			content, problems := Convert(p.text, resolve)
			for _, tag := range problems.Tags {
				im.report.unknownTags = append(im.report.unknownTags, record{p.id, tag})
			}
			for _, link := range problems.Links {
				im.report.lostLinks = append(im.report.lostLinks, record{p.id, link})
			}
			// A quote can repeat a picture.
			for _, address := range unique(problems.Pictures) {
				im.report.lostPictures = append(im.report.lostPictures, record{p.id, address})
			}
			summary := excerpt.FromHTML(content)
			if summary == "" && showsPhoto(content) {
				summary = "Фото"
			}
			return []any{p.id, p.topicID, p.authorID, p.guestName, content, summary, p.createdAt}, nil
		}))
	if err != nil {
		return err
	}
	_, err = im.tx.Exec(ctx, "ANALYZE old_posts")
	return err
}

// importTopics does not update the channel and the marks, because the admins change them on this site.
func (im *importer) importTopics(ctx context.Context) error {
	if err := ReserveIDs(ctx, im.tx, "topics", im.data.maxTopic); err != nil {
		return err
	}
	if _, err := im.tx.Exec(ctx, `CREATE TEMP TABLE old_topics (id bigint PRIMARY KEY, channel_id bigint NOT NULL, title text NOT NULL,
		pinned boolean NOT NULL, closed boolean NOT NULL) ON COMMIT DROP`); err != nil {
		return err
	}
	ids := slices.Sorted(maps.Keys(im.data.topics))
	if _, err := im.tx.CopyFrom(ctx, pgx.Identifier{"old_topics"}, []string{"id", "channel_id", "title", "pinned", "closed"},
		pgx.CopyFromSlice(len(ids), func(i int) ([]any, error) {
			t := im.data.topics[ids[i]]
			channelID := im.channels[t.forumID]
			if channelID == 0 {
				return nil, fmt.Errorf("the topic %d is in an unknown forum %d", t.id, t.forumID)
			}
			return []any{t.id, channelID, t.title, t.pinned, t.closed}, nil
		})); err != nil {
		return err
	}
	var err error
	im.report.topics, err = im.upsert(ctx, len(ids),
		"UPDATE topics t SET title = o.title FROM old_topics o WHERE t.phpbb_id = o.id AND t.title <> o.title",
		`INSERT INTO topics (id, phpbb_id, channel_id, title, pinned, closed)
			SELECT id, id, channel_id, title, pinned, closed FROM old_topics o
			WHERE NOT EXISTS (SELECT FROM topics WHERE phpbb_id = o.id) ORDER BY id`)
	if err != nil {
		return err
	}
	for from, to := range im.data.moved {
		if _, err := im.tx.Exec(ctx, "INSERT INTO phpbb_moved_topics (phpbb_id, topic_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", from, to); err != nil {
			return err
		}
	}
	return nil
}

func (im *importer) importPosts(ctx context.Context) error {
	if err := ReserveIDs(ctx, im.tx, "posts", im.data.maxPost); err != nil {
		return err
	}
	var err error
	im.report.posts, err = im.upsert(ctx, len(im.data.posts),
		`UPDATE posts p SET author_id = o.author_id, guest_name = o.guest_name, html = o.html, excerpt = o.excerpt,
			created_at = o.created_at
			FROM old_posts o WHERE p.phpbb_id = o.id
			AND (p.author_id, p.guest_name, p.html, p.excerpt, p.created_at)
				IS DISTINCT FROM (o.author_id, o.guest_name, o.html, o.excerpt, o.created_at)`,
		`INSERT INTO posts (id, phpbb_id, topic_id, author_id, guest_name, html, excerpt, created_at)
			SELECT id, id, topic_id, author_id, guest_name, html, excerpt, created_at FROM old_posts o
			WHERE NOT EXISTS (SELECT FROM posts WHERE phpbb_id = o.id) ORDER BY id`)
	if err != nil {
		return err
	}
	// Without it, the first pages after the import are slow.
	_, err = im.tx.Exec(ctx, "ANALYZE users, channels, topics, posts")
	return err
}

func (im *importer) upsert(ctx context.Context, total int, update, insert string) (counts, error) {
	updated, err := im.tx.Exec(ctx, update)
	if err != nil {
		return counts{}, fmt.Errorf("update: %w", err)
	}
	added, err := im.tx.Exec(ctx, insert)
	if err != nil {
		return counts{}, fmt.Errorf("insert: %w", err)
	}
	return counts{added.RowsAffected(), updated.RowsAffected(), int64(total) - added.RowsAffected() - updated.RowsAffected()}, nil
}
