package wordpress

import (
	"context"
	"errors"
	"fmt"
	"html"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/excerpt"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

var errTrial = errors.New("trial")

// Options are the places of the import. FilesDir is the directory of wordpress-copy.
type Options struct {
	Schema, FilesDir, MediaDir string
	Mapping                    Mapping
	Trial                      bool
}

// oldPost has the fields in the order of the columns in readPosts.
type oldPost struct {
	ID, Author  int64
	Title, Name string
	Text, Video string
	Cover       int64
	CreatedAt   time.Time
}

// oldComment has the fields in the order of the columns in readComments.
type oldComment struct {
	ID, Post  int64
	Name      string
	Account   int64
	Text      string
	CreatedAt time.Time
}

// person is the author of a post on this site: a user or a name.
type person struct {
	userID *int64
	guest  *string
}

type importer struct {
	Options
	tx     pgx.Tx
	schema string
	report *Report

	posts       []oldPost
	comments    []oldComment
	attachments attachments
	library     *library

	// The keys are the IDs of the old forum.
	channels, forumTopics, forumUsers map[int64]int64
	// users and topics have the WordPress IDs as keys.
	users, topics map[int64]int64
	names         map[string]int64
}

// Import moves the raw copy into the tables of the site in one transaction. A trial does the same, but saves nothing.
func Import(ctx context.Context, pool *pgxpool.Pool, options Options) (*Report, error) {
	report := &Report{}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		im := importer{Options: options, tx: tx, schema: pgx.Identifier{options.Schema}.Sanitize(), report: report}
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

// run writes the files before it takes the locks that stop the site, because the files need some minutes.
func (im *importer) run(ctx context.Context) error {
	for _, step := range []struct {
		name string
		run  func(context.Context) error
	}{
		{"check the database", im.check},
		{"read the copy", im.read},
		{"check the mapping", im.checkMapping},
		{"check the authors", im.checkAuthors},
		{"save the files", im.saveFiles},
		{"import authors", im.importAuthors},
		{"import topics", im.importTopics},
		{"import posts", im.importPosts},
	} {
		if err := step.run(ctx); err != nil {
			if _, ok := errors.AsType[stopError](err); ok {
				return err
			}
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}

// stopError is a reason to stop that the person can remove.
type stopError string

func (e stopError) Error() string { return string(e) }

func stop(format string, args ...any) error { return stopError(fmt.Sprintf(format, args...)) }

func (im *importer) check(ctx context.Context) error {
	var free, hasCopy, hasTables bool
	if err := im.tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1, hashtext(current_schema())),
			to_regclass($2) IS NOT NULL AND to_regclass($3) IS NOT NULL, EXISTS (SELECT FROM pg_attribute WHERE attrelid = to_regclass('topics') AND attname = 'cover_large')`,
		phpbb.ImportLock, im.schema+".posts", im.schema+".files").Scan(&free, &hasCopy, &hasTables); err != nil {
		return err
	}
	switch {
	case !free:
		return stop("другой импорт ещё идёт")
	case !hasCopy:
		return stop("в схеме «%s» нет полной копии старого сайта: сначала запустите wordpress-copy", im.Schema)
	case !hasTables:
		return stop("в базе нет таблиц для импорта: сначала запустите сайт этой версии")
	}
	var hasOwner, hasForum bool
	if err := im.tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM users WHERE role = 'owner'), EXISTS (SELECT FROM phpbb_forums)").
		Scan(&hasOwner, &hasForum); err != nil {
		return err
	}
	if !hasOwner {
		return stop("на сайте нет владельца: сначала зарегистрируйте его аккаунт")
	}
	if !hasForum {
		return stop("старый форум ещё не перенесён: сначала запустите phpbb-import")
	}
	if info, err := os.Stat(im.FilesDir); err != nil || !info.IsDir() {
		return stop("нет папки «%s» с файлами статей: её создаёт wordpress-copy", im.FilesDir)
	}
	return nil
}

func (im *importer) read(ctx context.Context) error {
	meta := func(key string) string {
		return "coalesce((SELECT meta_value FROM " + im.schema + ".postmeta WHERE post_id = p.id AND meta_key = '" + key + "' LIMIT 1), '')"
	}
	rows, err := im.tx.Query(ctx, `SELECT p.id, p.post_author, p.post_title, p.post_name, p.post_content, `+meta("siiimple_video")+`,
			coalesce(nullif(`+meta("_thumbnail_id")+`, '')::bigint, 0), p.post_date_gmt AT TIME ZONE 'UTC'
		FROM `+im.schema+`.posts p WHERE p.post_type = 'post' ORDER BY p.post_date_gmt, p.id`)
	if err != nil {
		return err
	}
	if im.posts, err = pgx.CollectRows(rows, pgx.RowToStructByPos[oldPost]); err != nil {
		return err
	}
	rows, err = im.tx.Query(ctx, `SELECT comment_id, comment_post_id, comment_author, user_id, comment_content, comment_date_gmt AT TIME ZONE 'UTC'
		FROM `+im.schema+`.comments ORDER BY comment_date_gmt, comment_id`)
	if err != nil {
		return err
	}
	if im.comments, err = pgx.CollectRows(rows, pgx.RowToStructByPos[oldComment]); err != nil {
		return err
	}
	if im.attachments, err = readAttachments(ctx, im.tx, im.Schema); err != nil {
		return err
	}
	if im.channels, err = im.ids(ctx, "SELECT phpbb_id, channel_id FROM phpbb_forums"); err != nil {
		return err
	}
	if im.forumTopics, err = im.ids(ctx, "SELECT phpbb_id, topic_id FROM phpbb_moved_topics UNION ALL SELECT phpbb_id, id FROM topics WHERE phpbb_id IS NOT NULL"); err != nil {
		return err
	}
	im.forumUsers, err = im.ids(ctx, "SELECT phpbb_id, id FROM users WHERE phpbb_id IS NOT NULL")
	return err
}

func (im *importer) ids(ctx context.Context, query string, args ...any) (map[int64]int64, error) {
	rows, err := im.tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	ids := map[int64]int64{}
	var from, to int64
	_, err = pgx.ForEachRow(rows, []any{&from, &to}, func() error {
		ids[from] = to
		return nil
	})
	return ids, err
}

// checkMapping also removes the posts that must not come to the site.
func (im *importer) checkMapping(context.Context) error {
	for _, p := range im.posts {
		mapped, ok := im.Mapping.Posts[p.ID]
		if !ok {
			return stop("записи %d нет в файле articles.tsv", p.ID)
		}
		if mapped.Kind == kindSkip {
			im.report.skippedPosts = append(im.report.skippedPosts, p.ID)
			continue
		}
		if im.channels[mapped.Forum] == 0 {
			return stop("запись %d: на сайте нет канала старого форума %d", p.ID, mapped.Forum)
		}
		for _, topic := range mapped.Topics {
			if im.forumTopics[topic] == 0 {
				return stop("запись %d: на сайте нет темы старого форума %d", p.ID, topic)
			}
		}
		author, ok := im.Mapping.Authors[p.Author]
		if !ok {
			return stop("автора %d (запись %d) нет в файле authors.tsv", p.Author, p.ID)
		}
		if author.User != 0 && im.forumUsers[author.User] == 0 {
			return stop("автор %d: на сайте нет пользователя старого форума %d", p.Author, author.User)
		}
	}
	im.posts = slices.DeleteFunc(im.posts, func(p oldPost) bool { return im.Mapping.Posts[p.ID].Kind == kindSkip })
	im.names = map[string]int64{}
	for _, p := range im.posts {
		im.names[p.Name] = p.ID
		if im.Mapping.Authors[p.Author].Check != "" && !slices.Contains(im.report.unconfirmed, p.Author) {
			im.report.unconfirmed = append(im.report.unconfirmed, p.Author)
		}
	}
	if len(im.report.unconfirmed) > 0 && !im.Trial {
		return stop("авторы %s связаны с форумом только по нику: проверьте, что это те же люди, и уберите пометку «%s» в authors.tsv",
			joinIDs(im.report.unconfirmed), checkNickname)
	}
	return nil
}

// newAuthors are the authors of the posts who are not users of the old forum.
func (im *importer) newAuthors() []int64 {
	var ids []int64
	for _, p := range im.posts {
		if im.Mapping.Authors[p.Author].User == 0 && !slices.Contains(ids, p.Author) {
			ids = append(ids, p.Author)
		}
	}
	slices.Sort(ids)
	return ids
}

// checkAuthors never connects an author to an account with the same nickname: it can be a different person.
func (im *importer) checkAuthors(ctx context.Context) error {
	rows, err := im.tx.Query(ctx, `SELECT format('%s («%s»)', a.id, a.display_name)
		FROM `+im.schema+`.users a JOIN users u ON lower(u.username) = lower(a.display_name)
		WHERE a.id = ANY($1) AND u.wordpress_id IS DISTINCT FROM a.id AND NOT EXISTS (SELECT FROM users WHERE wordpress_id = a.id)
		ORDER BY a.id`, im.newAuthors())
	if err != nil {
		return err
	}
	taken, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if len(taken) > 0 {
		return stop("никнеймы новых авторов уже заняты на сайте: %s", strings.Join(taken, ", "))
	}
	return nil
}

// saveFiles converts the texts for the first time, only to find the files that they need.
func (im *importer) saveFiles(ctx context.Context) error {
	files, err := readFiles(ctx, im.tx, im.Schema)
	if err != nil {
		return err
	}
	if im.library, err = openLibrary(ctx, im.FilesDir, files); err != nil {
		return err
	}
	if im.Trial {
		return nil
	}
	sources := im.sources(
		func(string, int64) (string, bool) { return "/", true },
		func([]phpbb.Target) (string, bool) { return "/", true },
	)
	names := map[string]bool{}
	for _, p := range im.posts {
		content, _, err := sources.Convert(Text{p.ID, p.Text, p.Video}, im.attachments)
		if err != nil {
			return fmt.Errorf("convert the post %d: %w", p.ID, err)
		}
		for _, match := range articleFile.FindAllStringSubmatch(content, -1) {
			names[match[1]] = true
		}
		cover, large := im.covers(p)
		for _, name := range []*string{cover, large} {
			if name != nil {
				names[*name] = true
			}
		}
	}
	for _, comment := range im.comments {
		content, _, err := sources.Convert(Text{PostID: comment.Post, Source: comment.Text}, attachments{})
		if err != nil {
			return fmt.Errorf("convert the comment %d: %w", comment.ID, err)
		}
		for _, match := range articleFile.FindAllStringSubmatch(content, -1) {
			names[match[1]] = true
		}
	}
	return im.library.save(ctx, media.ArticlesDir(im.MediaDir), names)
}

func (im *importer) sources(post func(string, int64) (string, bool), forum func([]phpbb.Target) (string, bool)) Sources {
	return Sources{
		Photo: func(address string) (Photo, bool) {
			photo, ok := im.library.photos[address]
			return photo, ok
		},
		Document: func(address string) (string, bool) {
			document, ok := im.library.documents[address]
			return document, ok
		},
		Post: post, Forum: forum,
	}
}

// covers returns the names of the thumbnail and of the image for the large block. A name is nil if there is no such image.
func (im *importer) covers(p oldPost) (cover, large *string) {
	photo, ok := im.library.photos[uploads+im.attachments.byID[p.Cover].File]
	if !ok {
		return nil, nil
	}
	name := func(picture Picture) *string {
		return new(strings.TrimPrefix(picture.Address, media.ArticleURL("")))
	}
	if photo.Medium.Width >= minLargeCover {
		large = name(photo.Medium)
	}
	return name(photo.Thumbnail), large
}

func (im *importer) importAuthors(ctx context.Context) error {
	// This also stops registration until the end, so no new account can take a nickname. Pages and login work.
	if err := phpbb.ReserveIDs(ctx, im.tx, "users", 0); err != nil {
		return err
	}
	if err := im.checkAuthors(ctx); err != nil {
		return err
	}
	authors := im.newAuthors()
	tag, err := im.tx.Exec(ctx, `INSERT INTO users (wordpress_id, username, email, created_at)
		SELECT id, display_name, nullif(user_email, ''), user_registered AT TIME ZONE 'UTC' FROM `+im.schema+`.users a
		WHERE id = ANY($1) AND NOT EXISTS (SELECT FROM users WHERE wordpress_id = a.id) ORDER BY id`, authors)
	if err != nil {
		return err
	}
	im.report.authors = counts{added: tag.RowsAffected(), unchanged: int64(len(authors)) - tag.RowsAffected()}
	// The account of a comment is the same person as a user of the forum only if exactly one has its email.
	if im.users, err = im.ids(ctx, `SELECT a.id, min(u.id) FROM `+im.schema+`.users a JOIN users u ON lower(u.email) = lower(a.user_email)
		WHERE a.user_email <> '' AND u.phpbb_id IS NOT NULL GROUP BY a.id HAVING count(*) = 1`); err != nil {
		return err
	}
	added, err := im.ids(ctx, "SELECT wordpress_id, id FROM users WHERE wordpress_id = ANY($1)", authors)
	if err != nil {
		return err
	}
	for id, author := range im.Mapping.Authors {
		switch {
		case author.User != 0 && im.forumUsers[author.User] != 0:
			im.users[id] = im.forumUsers[author.User]
		case added[id] != 0:
			im.users[id] = added[id]
		default:
			delete(im.users, id)
		}
	}
	for _, id := range authors {
		if im.users[id] == 0 {
			return stop("автора %d нет в копии старого сайта", id)
		}
	}
	return nil
}

// importTopics does not update the channel, the kind and the marks, because the admins change them on this site.
func (im *importer) importTopics(ctx context.Context) error {
	if err := phpbb.ReserveIDs(ctx, im.tx, "topics", 0); err != nil {
		return err
	}
	for _, p := range im.posts {
		title, mapped := strings.TrimSpace(html.UnescapeString(p.Title)), im.Mapping.Posts[p.ID]
		cover, large := im.covers(p)
		if cover == nil && mapped.Kind == kindArticle {
			im.report.withoutCover = append(im.report.withoutCover, p.ID)
		}
		if err := im.upsert(ctx, &im.report.topics,
			"UPDATE topics SET title = $2, cover = $3, cover_large = $4 WHERE wordpress_id = $1 AND (title, cover, cover_large) IS DISTINCT FROM ($2, $3, $4)",
			[]any{p.ID, title, cover, large},
			`INSERT INTO topics (wordpress_id, title, cover, cover_large, channel_id, kind) SELECT $1, $2, $3, $4, $5, $6
				WHERE NOT EXISTS (SELECT FROM topics WHERE wordpress_id = $1)`,
			[]any{p.ID, title, cover, large, im.channels[mapped.Forum], mapped.Kind}); err != nil {
			return fmt.Errorf("post %d: %w", p.ID, err)
		}
	}
	var err error
	if im.topics, err = im.ids(ctx, "SELECT wordpress_id, id FROM topics WHERE wordpress_id IS NOT NULL"); err != nil {
		return err
	}
	for _, p := range im.posts {
		forumTopics := []int64{}
		for _, topic := range im.Mapping.Posts[p.ID].Topics {
			forumTopics = append(forumTopics, im.forumTopics[topic])
		}
		if _, err := im.tx.Exec(ctx, "DELETE FROM article_topics WHERE article_id = $1 AND topic_id <> ALL($2)", im.topics[p.ID], forumTopics); err != nil {
			return err
		}
		if _, err := im.tx.Exec(ctx, "INSERT INTO article_topics SELECT $1, unnest($2::bigint[]) ON CONFLICT DO NOTHING", im.topics[p.ID], forumTopics); err != nil {
			return err
		}
	}
	return nil
}

func (im *importer) upsert(ctx context.Context, c *counts, update string, updateArgs []any, insert string, insertArgs []any) error {
	updated, err := im.tx.Exec(ctx, update, updateArgs...)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	added, err := im.tx.Exec(ctx, insert, insertArgs...)
	if err != nil {
		return fmt.Errorf("insert: %w", err)
	}
	c.updated += updated.RowsAffected()
	c.added += added.RowsAffected()
	c.unchanged += 1 - updated.RowsAffected() - added.RowsAffected()
	return nil
}

func (im *importer) importPosts(ctx context.Context) error {
	if err := phpbb.ReserveIDs(ctx, im.tx, "posts", 0); err != nil {
		return err
	}
	var failed error
	sources := im.sources(im.findPost, func(targets []phpbb.Target) (string, bool) {
		address, err := im.findForum(ctx, targets)
		failed = errors.Join(failed, err)
		return address, address != ""
	})
	comments := map[int64][]oldComment{}
	for _, comment := range im.comments {
		if im.topics[comment.Post] == 0 || im.Mapping.Posts[comment.Post].Kind == kindSkip {
			im.report.lostComments = append(im.report.lostComments, comment.ID)
			continue
		}
		comments[comment.Post] = append(comments[comment.Post], comment)
	}
	for _, p := range im.posts {
		content, problems, err := sources.Convert(Text{p.ID, p.Text, p.Video}, im.attachments)
		if err = errors.Join(err, failed); err != nil {
			return fmt.Errorf("convert the post %d: %w", p.ID, err)
		}
		im.report.add("запись", p.ID, problems)
		userID := im.users[p.Author]
		if err := im.savePost(ctx, &im.report.posts, "wordpress_id", p.ID, p.ID, person{userID: &userID}, content, p.CreatedAt); err != nil {
			return fmt.Errorf("post %d: %w", p.ID, err)
		}
		for _, comment := range comments[p.ID] {
			content, problems, err := sources.Convert(Text{PostID: p.ID, Source: comment.Text}, attachments{})
			if err = errors.Join(err, failed); err != nil {
				return fmt.Errorf("convert the comment %d: %w", comment.ID, err)
			}
			im.report.add("комментарий", comment.ID, problems)
			if err := im.savePost(ctx, &im.report.comments, "wordpress_comment_id", comment.ID, p.ID, im.commentAuthor(comment), content, comment.CreatedAt); err != nil {
				return fmt.Errorf("comment %d: %w", comment.ID, err)
			}
		}
	}
	// Without it, the first pages after the import are slow.
	_, err := im.tx.Exec(ctx, "ANALYZE users, topics, posts, article_topics")
	return err
}

// commentAuthor does not use the email of a comment without a login, because anybody could write it.
func (im *importer) commentAuthor(c oldComment) person {
	if userID := im.users[c.Account]; userID != 0 {
		return person{userID: &userID}
	}
	name := strings.TrimSpace(html.UnescapeString(c.Name))
	return person{guest: &name}
}

func (im *importer) savePost(ctx context.Context, c *counts, idColumn string, id, topic int64, author person, content string, createdAt time.Time) error {
	values := []any{id, author.userID, author.guest, content, excerpt.FromHTML(content), createdAt}
	return im.upsert(ctx, c,
		`UPDATE posts SET author_id = $2, guest_name = $3, html = $4, excerpt = $5, created_at = $6 WHERE `+idColumn+` = $1
			AND (author_id, guest_name, html, excerpt, created_at) IS DISTINCT FROM ($2, $3, $4, $5, $6)`, values,
		`INSERT INTO posts (`+idColumn+`, author_id, guest_name, html, excerpt, created_at, topic_id) SELECT $1, $2, $3, $4, $5, $6, $7
			WHERE NOT EXISTS (SELECT FROM posts WHERE `+idColumn+` = $1)`, append(values, im.topics[topic]))
}

func (im *importer) findPost(name string, id int64) (string, bool) {
	if name != "" {
		id = im.names[name]
	}
	if im.topics[id] == 0 || im.Mapping.Posts[id].Kind == kindSkip {
		return "", false
	}
	return fmt.Sprintf("/topics/%d/", im.topics[id]), true
}

// findForum returns an empty address if no target exists.
func (im *importer) findForum(ctx context.Context, targets []phpbb.Target) (string, error) {
	for _, t := range targets {
		query, args := "", []any{t.ID}
		switch t.Kind {
		case phpbb.TargetPost:
			query = "SELECT format('/posts/%s/', id) FROM posts WHERE phpbb_id = $1"
		case phpbb.TargetStart:
			query, args = "SELECT format('/posts/%s/', id) FROM posts WHERE topic_id = $1 ORDER BY id LIMIT 1 OFFSET $2", []any{im.forumTopics[t.ID], t.Start}
		case phpbb.TargetTopic:
			query, args = "SELECT format('/topics/%s/', id) FROM topics WHERE id = $1", []any{im.forumTopics[t.ID]}
		case phpbb.TargetForum:
			query = "SELECT format('/channels/%s/', channel_id) FROM phpbb_forums WHERE phpbb_id = $1"
		}
		var address string
		err := im.tx.QueryRow(ctx, query, args...).Scan(&address)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		return address, err
	}
	return "", nil
}
