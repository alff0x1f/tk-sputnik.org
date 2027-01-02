package wordpress_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/wordpress"
)

// forum has invented data of an earlier import from the old forum. The users 21 and 22 have the same email.
const forum = `
INSERT INTO users (id, phpbb_id, username, email) VALUES (20, 20, 'Анна', 'anna@example.com'), (21, 21, 'Борис', 'same@example.com'),
	(22, 22, 'Борис2', 'same@example.com'), (23, 23, 'Вера', 'VERA@example.com');
INSERT INTO channels (id, name, description, position, audience, hidden_at) VALUES (11, 'Походы', '', 1, 'all', NULL), (19, 'Орг', '', 2, 'all', now());
INSERT INTO phpbb_forums VALUES (11, 11), (19, 19);
INSERT INTO topics (id, phpbb_id, channel_id, title) VALUES (70, 70, 11, 'Обсуждение'), (71, 71, 19, 'Закрытая');
INSERT INTO phpbb_moved_topics VALUES (69, 70);
INSERT INTO posts (id, phpbb_id, topic_id, author_id, html) VALUES (700, 700, 70, 20, 'а'), (701, 701, 70, 21, 'б'), (710, 710, 71, 21, 'в')`

// oldSite has invented data. The post 5 and the comment 5 have the same ID on purpose.
const oldSite = `
CREATE TABLE posts (id bigint, post_author bigint, post_date_gmt timestamp, post_type text, post_name text, post_title text, post_content text,
	post_excerpt text, post_parent bigint, menu_order bigint);
INSERT INTO posts VALUES
	(5, 1, '2010-06-01 10:00', 'post', 'pohod', 'Поход &amp; река', 'Текст <img src="http://veloufa.ru/wp-content/uploads/big.jpg">
		<a href="http://veloufa.ru/video/">видео</a> <a href="http://veloufa.ru/skipped/">дубль</a>
		<a href="http://forum.veloufa.ru/viewtopic.php?t=69&start=1">форум</a> <a href="http://veloufa.ru/wp-content/uploads/track.kml">трек</a>
		<img src="http://a.example/lost.jpg"> [form id="1"]', '', 0, 0),
	(6, 2, '2011-06-01 10:00', 'post', 'video', 'Видео', '', '', 0, 0),
	(7, 2, '2011-07-01 10:00', 'post', 'skipped', 'Дубль', 'x', '', 0, 0),
	(8, 1, '2011-07-01 10:00', 'page', 'page', 'Страница', 'x', '', 0, 0),
	(9, 1, '2010-06-01 10:00', 'attachment', 'a', 'a', '', '', 5, 0);
CREATE TABLE postmeta (post_id bigint, meta_key text, meta_value text);
INSERT INTO postmeta VALUES (5, '_thumbnail_id', '9'), (9, '_wp_attached_file', 'big.jpg'), (6, 'siiimple_video', 'http://www.youtube.com/embed/Q1');
CREATE TABLE users (id bigint, user_login text, user_email text, user_registered timestamp, display_name text);
INSERT INTO users VALUES (1, 'anna', 'anna@example.com', '2009-01-01', 'Анна'), (2, 'loginza1', 'new@example.com', '2009-02-01', 'Новый автор'),
	(3, 'vera', 'vera@example.com', '2009-03-01', 'Верочка'), (4, 'boris', 'same@example.com', '2009-04-01', 'Борис'), (5, 'nomail', '', '2009-05-01', 'Без почты');
CREATE TABLE comments (comment_id bigint, comment_post_id bigint, comment_author text, comment_author_email text, comment_date_gmt timestamp,
	comment_content text, comment_parent bigint, user_id bigint);
INSERT INTO comments VALUES (5, 5, 'Верочка', 'vera@example.com', '2010-06-03 10:00', 'Второй', 0, 3),
	(4, 5, 'Вера &amp; Ко', 'vera@example.com', '2010-06-04 10:00', 'Третий, без входа', 5, 0),
	(6, 5, 'Борис', 'same@example.com', '2010-06-02 10:00', 'Первый', 0, 4), (7, 6, 'Новый автор', '', '2011-06-02 10:00', 'Мой <b>ответ</b>', 0, 2),
	(8, 8, 'Гость', '', '2011-06-02 10:00', 'К странице', 0, 0), (9, 7, 'Гость', '', '2011-06-02 10:00', 'К дублю', 0, 0);
CREATE TABLE files (address text PRIMARY KEY, name text)`

type site struct {
	t       *testing.T
	pool    *pgxpool.Pool
	address string
	options wordpress.Options
}

func startSite(t *testing.T) site {
	t.Helper()
	mediaDir := t.TempDir()
	pool, address := apptest.StartWithMedia(t, mediaDir)
	schema := queryText(t, pool, "SELECT current_schema() || '_copy'")
	s := site{t, pool, address, wordpress.Options{Schema: schema, FilesDir: t.TempDir(), MediaDir: mediaDir, Mapping: wordpress.Mapping{
		Posts:   map[int64]wordpress.MappedPost{5: {Forum: 11, Kind: "article", Topics: []int64{69, 71}}, 6: {Forum: 11, Kind: "discussion"}, 7: {Forum: 11, Kind: "skip"}},
		Authors: map[int64]wordpress.MappedAuthor{1: {User: 20}, 2: {}},
	}}}
	s.exec("CREATE SCHEMA " + schema)
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })
	s.exec("SET LOCAL search_path = " + schema + ";" + oldSite)
	s.addFile("big.jpg", encodeImage(t, 2000, 1000, "jpeg"), "jpeg")
	s.addFile("track.kml", []byte("<kml/>"), "kml")
	return s
}

func encodeImage(t *testing.T, width, height int, format string) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	if format == "transparent png" {
		img.SetNRGBA(0, 0, color.NRGBA{})
	}
	var b bytes.Buffer
	var err error
	switch format {
	case "jpeg":
		err = jpeg.Encode(&b, img, nil)
	case "gif":
		err = gif.Encode(&b, img, nil)
	default:
		err = png.Encode(&b, img)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// addFile returns the name that wordpress-copy gives to the file.
func (s site) addFile(address string, content []byte, extension string) string {
	s.t.Helper()
	name := media.Name(content, extension)
	if err := media.Save(s.options.FilesDir, name, content); err != nil {
		s.t.Fatal(err)
	}
	s.exec("INSERT INTO "+s.options.Schema+".files VALUES ($1, $2)", "http://veloufa.ru/wp-content/uploads/"+address, name)
	return name
}

func (s site) exec(query string, args ...any) {
	s.t.Helper()
	if _, err := s.pool.Exec(s.t.Context(), query, args...); err != nil {
		s.t.Fatal(err)
	}
}

func (s site) run() string {
	s.t.Helper()
	report, err := wordpress.Import(s.t.Context(), s.pool, s.options)
	if err != nil {
		s.t.Fatal(err)
	}
	var b strings.Builder
	if err := report.Write(&b); err != nil {
		s.t.Fatal(err)
	}
	return b.String()
}

// state is all data that an import can change, the next IDs included.
func (s site) state() string {
	s.t.Helper()
	var parts []string
	for _, table := range []string{"users", "channels", "topics", "posts", "article_topics", "phpbb_forums", "phpbb_moved_topics"} {
		parts = append(parts, table+": "+queryText(s.t, s.pool, "SELECT string_agg(x::text, E'\n' ORDER BY x::text) FROM "+table+" x"))
	}
	for _, table := range []string{"users", "topics", "posts"} {
		parts = append(parts, queryText(s.t, s.pool, "SELECT last_value + is_called::int FROM "+table+"_id_seq"))
	}
	return strings.Join(parts, "\n")
}

func (s site) files() []string {
	s.t.Helper()
	var names []string
	if err := fs.WalkDir(os.DirFS(s.options.MediaDir), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			names = append(names, path)
		}
		return err
	}); err != nil {
		s.t.Fatal(err)
	}
	return names
}

func (s site) expectQuery(name, query, want string) {
	s.t.Helper()
	expect(s.t, name, queryText(s.t, s.pool, query), want)
}

func (s site) expectLastPosts(name string) {
	s.t.Helper()
	s.expectQuery(name, `SELECT count(*) > 0 AND bool_and((t.last_post_id, t.last_post_at) IS NOT DISTINCT FROM (p.id, p.created_at))
		FROM topics t LEFT JOIN posts p ON p.id = (SELECT max(id) FROM posts WHERE topic_id = t.id)`, "true")
}

func TestImport(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	apptest.Register(t, s.address, "Владелец")
	s.exec(forum)

	before := s.state()
	s.options.Trial = true
	trial := s.run()
	expect(t, "state after a trial", s.state(), before)
	if files := s.files(); len(files) > 0 {
		t.Errorf("a trial wrote %v", files)
	}

	s.options.Trial = false
	report := s.run()
	expect(t, "report of the import", report, trial)
	expect(t, "report", report, `Новые авторы: новых 1, обновлено 0, без изменений 0
Темы: новых 2, обновлено 0, без изменений 0
Тексты записей: новых 2, обновлено 0, без изменений 0
Комментарии: новых 4, обновлено 0, без изменений 0

Пропущенные записи (skip в articles.tsv): 1
  7

Пропущенные комментарии, у которых нет опубликованной записи: 2
  8, 9

Изображения без файла: 1
  запись 5: http://a.example/lost.jpg

Внутренние ссылки без цели: 1
  запись 5: http://veloufa.ru/skipped/

Неизвестные шорткоды: 1
  запись 5: form
`)
	s.expectQuery("topics", "SELECT string_agg(concat_ws(' ', wordpress_id, title, channel_id, kind, cover IS NOT NULL), '; ' ORDER BY id) FROM topics WHERE wordpress_id IS NOT NULL",
		"5 Поход & река 11 article t; 6 Видео 11 discussion f")
	s.expectLastPosts("last posts")
	s.expectQuery("order and authors of the posts", `SELECT string_agg(concat_ws(' ', p.wordpress_id, p.wordpress_comment_id, coalesce(u.username, '(' || p.guest_name || ')'), p.excerpt), '; ' ORDER BY p.id)
		FROM posts p LEFT JOIN users u ON u.id = p.author_id JOIN topics t ON t.id = p.topic_id AND t.wordpress_id IS NOT NULL WHERE p.wordpress_comment_id IS NOT NULL`,
		"6 (Борис) Первый; 5 Вера Второй; 4 (Вера & Ко) Третий, без входа; 7 Новый автор Мой ответ")
	s.expectQuery("author and date of the article", "SELECT u.username || ' ' || (p.created_at AT TIME ZONE 'UTC') FROM posts p JOIN users u ON u.id = p.author_id WHERE p.wordpress_id = 5", "Анна 2010-06-01 10:00:00")
	s.expectQuery("new author", "SELECT concat_ws(' ', username, email, password_hash, created_at::date) FROM users WHERE wordpress_id = 2", "Новый автор new@example.com 2009-02-01")
	s.expectQuery("connected topics", "SELECT string_agg(topic_id::text, ' ' ORDER BY topic_id) FROM article_topics", "70 71")
	text := queryText(t, s.pool, "SELECT html FROM posts WHERE wordpress_id = 5")
	video := queryText(t, s.pool, "SELECT id FROM topics WHERE wordpress_id = 6")
	for _, want := range []string{`<a href="/topics/` + video + `/">видео</a>`, `<a href="/posts/701/">форум</a>`, `-1024.jpeg" width="1024" height="512"`, `download="track.kml">трек</a>`} {
		if !strings.Contains(text, want) {
			t.Errorf("the text has no %s: %s", want, text)
		}
	}

	// The admins change an article on this site, and a person changes the mapping.
	state, files := s.state(), s.files()
	if again := s.run(); !strings.Contains(again, "Темы: новых 0, обновлено 0, без изменений 2") || !strings.Contains(again, "Комментарии: новых 0, обновлено 0, без изменений 4") {
		t.Errorf("second report:\n%s", again)
	}
	expect(t, "state after the second import", s.state(), state)
	s.expectLastPosts("last posts after the second import")
	expect(t, "files after the second import", strings.Join(s.files(), " "), strings.Join(files, " "))
	s.exec("UPDATE topics SET channel_id = 19, kind = 'discussion', pinned = true, closed = true, title = 'x', archived_at = '2027-01-01', deleted_at = '2027-01-02', deleted_by = (SELECT id FROM users WHERE username = 'Владелец') WHERE wordpress_id = 5")
	s.exec("UPDATE posts SET html = 'x' WHERE wordpress_comment_id = 5")
	s.options.Mapping.Posts[5] = wordpress.MappedPost{Forum: 11, Kind: "article", Topics: []int64{70}}
	changed := s.run()
	if !strings.Contains(changed, "Темы: новых 0, обновлено 1, без изменений 1") || !strings.Contains(changed, "Комментарии: новых 0, обновлено 1, без изменений 3") {
		t.Errorf("third report:\n%s", changed)
	}
	s.expectQuery("changes of the admins", `SELECT concat_ws(' ', title, channel_id, kind, pinned, closed, archived_at::date, deleted_at::date, username)
		FROM topics t JOIN users u ON u.id = t.deleted_by WHERE t.wordpress_id = 5`, "Поход & река 19 discussion t t 2027-01-01 2027-01-02 Владелец")
	s.expectLastPosts("last posts after a change")
	s.expectQuery("updated comment", "SELECT html FROM posts WHERE wordpress_comment_id = 5", "<p>Второй</p>")
	s.expectQuery("new connected topics", "SELECT string_agg(topic_id::text, ' ') FROM article_topics", "70")
}

func TestImportStops(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	mapping := s.options.Mapping
	fails := func(name, want string) {
		t.Helper()
		before := s.state()
		if _, err := wordpress.Import(t.Context(), s.pool, s.options); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", name, err, want)
		}
		expect(t, name+" changes the data", s.state(), before)
		if files := s.files(); len(files) > 0 {
			t.Errorf("%s wrote %v", name, files)
		}
	}
	fails("no owner", "нет владельца")
	apptest.Register(t, s.address, "Владелец")
	fails("no phpBB import", "phpbb-import")
	s.exec(forum)

	dir := s.options.FilesDir
	s.options.FilesDir = filepath.Join(dir, "nowhere")
	fails("no files", "нет папки")
	s.options.FilesDir = dir
	schema := s.options.Schema
	s.options.Schema = "nowhere"
	fails("no copy", "сначала запустите wordpress-copy")
	s.options.Schema = schema

	for _, tt := range []struct {
		name, want string
		posts      map[int64]wordpress.MappedPost
		authors    map[int64]wordpress.MappedAuthor
	}{
		{"unknown post", "записи 5 нет", map[int64]wordpress.MappedPost{6: mapping.Posts[6]}, mapping.Authors},
		{"unknown channel", "канала старого форума 99", map[int64]wordpress.MappedPost{5: {Forum: 99, Kind: "article"}}, mapping.Authors},
		{"unknown topic", "темы старого форума 98", map[int64]wordpress.MappedPost{5: {Forum: 11, Kind: "article", Topics: []int64{98}}}, mapping.Authors},
		{"unknown author", "автора 1 (запись 5)", mapping.Posts, map[int64]wordpress.MappedAuthor{2: {}}},
		{"unknown user", "пользователя старого форума 97", mapping.Posts, map[int64]wordpress.MappedAuthor{1: {User: 97}, 2: {}}},
	} {
		s.options.Mapping = wordpress.Mapping{Posts: tt.posts, Authors: tt.authors}
		fails(tt.name, tt.want)
	}
	s.options.Mapping = wordpress.Mapping{Posts: mapping.Posts, Authors: map[int64]wordpress.MappedAuthor{1: {User: 20, Check: "nickname"}, 2: {}}}
	fails("author with only the same nickname", "авторы 1 связаны с форумом только по нику")
	s.options.Trial = true
	if report := s.run(); !strings.Contains(report, "только ник (настоящий импорт остановится): 1\n  1\n") {
		t.Errorf("the trial does not show the author:\n%s", report)
	}
	s.options.Trial = false
	s.options.Mapping = mapping
	apptest.Register(t, s.address, "новый АВТОР")
	fails("taken nickname", "2 («Новый автор»)")
	s.exec("DELETE FROM users WHERE username = 'новый АВТОР'")

	tx, err := s.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "SELECT pg_advisory_xact_lock(7305128, hashtext(current_schema()))"); err != nil {
		t.Fatal(err)
	}
	fails("other import", "другой импорт")
	if err := tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.run()
}

func TestImportedFiles(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	apptest.Register(t, s.address, "Владелец")
	s.exec(forum)
	names := map[string]string{
		"opaque":      s.addFile("opaque.png", encodeImage(t, 1200, 600, "png"), "png"),
		"transparent": s.addFile("transparent.png", encodeImage(t, 600, 1200, "transparent png"), "png"),
		"gif":         s.addFile("a.gif", encodeImage(t, 1100, 500, "gif"), "gif"),
		"small":       s.addFile("small.png", encodeImage(t, 30, 20, "png"), "png"),
	}
	s.exec("UPDATE " + s.options.Schema + `.posts SET post_content = '<img src="http://veloufa.ru/wp-content/uploads/opaque.png">
		<img src="http://veloufa.ru/wp-content/uploads/transparent.png"><img src="http://veloufa.ru/wp-content/uploads/a.gif">
		<img src="http://veloufa.ru/wp-content/uploads/small.png"> <a href="http://veloufa.ru/wp-content/uploads/track.kml">трек</a>' WHERE id = 5`)
	s.run()
	guest := apptest.NewBrowser(t, s.address)
	for file, want := range map[string]struct {
		format        string
		width, height int
	}{
		names["opaque"]: {"png", 1200, 600}, smaller(names["opaque"], "-1024.jpeg"): {"jpeg", 1024, 512},
		smaller(names["transparent"], "-1024.png"): {"png", 512, 1024}, smaller(names["gif"], "-1024.gif"): {"gif", 1024, 465},
		names["small"]: {"png", 30, 20},
	} {
		resp, body := guest.Get(media.ArticleURL(file))
		config, format, err := image.DecodeConfig(strings.NewReader(body))
		if resp.StatusCode != http.StatusOK || err != nil || format != want.format || config.Width != want.width || config.Height != want.height {
			t.Errorf("%s: status %d, %s %dx%d, error %v, want %v", file, resp.StatusCode, format, config.Width, config.Height, err, want)
		}
		if cache := resp.Header.Get("Cache-Control"); !strings.Contains(cache, "immutable") {
			t.Errorf("%s: cache %q", file, cache)
		}
	}
	cover := queryText(t, s.pool, "SELECT cover FROM topics WHERE wordpress_id = 5")
	resp, body := guest.Get(media.ArticleURL(cover))
	if config, _, err := image.DecodeConfig(strings.NewReader(body)); err != nil || resp.StatusCode != http.StatusOK || config.Width != 640 || config.Height != 320 {
		t.Errorf("cover %s: status %d, %dx%d, error %v", cover, resp.StatusCode, config.Width, config.Height, err)
	}

	document := media.Name([]byte("<kml/>"), "kml")
	resp, body = guest.Get(media.ArticleURL(document))
	if resp.StatusCode != http.StatusOK || body != "<kml/>" || resp.Header.Get("Content-Disposition") != "attachment" ||
		resp.Header.Get("Content-Type") != "application/octet-stream" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("document: status %d, headers %v", resp.StatusCode, resp.Header)
	}
	for _, name := range []string{"", "x.kml", strings.Repeat("a", 64) + ".kml", strings.Repeat("a", 64) + ".html", "..%2Favatars%2F" + document, document + "%00"} {
		if resp, _ := guest.Get(media.ArticleURL(name)); resp.StatusCode != http.StatusNotFound || strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
			t.Errorf("%q: status %d, cache %q", name, resp.StatusCode, resp.Header.Get("Cache-Control"))
		}
	}
}

func TestImportLargeCovers(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	apptest.Register(t, s.address, "Владелец")
	s.exec(forum)
	schema := s.options.Schema
	attach := func(file string) {
		t.Helper()
		s.exec("UPDATE "+schema+".postmeta SET meta_value = $1 WHERE meta_key = '_wp_attached_file'", file)
	}
	large := func() string {
		t.Helper()
		return queryText(t, s.pool, "SELECT coalesce(cover_large, 'NULL') FROM topics WHERE wordpress_id = 5")
	}
	big := media.Name(encodeImage(t, 2000, 1000, "jpeg"), "jpeg")
	limit := s.addFile("limit.jpg", encodeImage(t, 640, 480, "jpeg"), "jpeg")
	s.addFile("narrow.jpg", encodeImage(t, 639, 480, "jpeg"), "jpeg")
	s.addFile("tall.jpg", encodeImage(t, 1000, 2000, "jpeg"), "jpeg")
	// The text must not need the files, so that only the cover saves them.
	s.exec("UPDATE " + schema + ".posts SET post_content = 'Текст' WHERE id = 5")

	guest := apptest.NewBrowser(t, s.address)
	for _, tt := range []struct {
		file, want string
		width      int
	}{
		{"big.jpg", smaller(big, "-1024.jpeg"), 1024}, {"limit.jpg", limit, 640}, {"narrow.jpg", "NULL", 0}, {"tall.jpg", "NULL", 0},
		{"missing.jpg", "NULL", 0},
	} {
		attach(tt.file)
		s.run()
		name := large()
		expect(t, tt.file, name, tt.want)
		if tt.width == 0 {
			continue
		}
		resp, body := guest.Get(media.ArticleURL(name))
		if config, _, err := image.DecodeConfig(strings.NewReader(body)); err != nil || resp.StatusCode != http.StatusOK || config.Width != tt.width {
			t.Errorf("%s: status %d, width %d, error %v", tt.file, resp.StatusCode, config.Width, err)
		}
	}

	attach("big.jpg")
	s.run()
	state, files := s.state(), strings.Join(s.files(), " ")
	// An earlier import did not have the field and did not save the file.
	s.exec("UPDATE topics SET cover_large = NULL")
	if err := os.Remove(filepath.Join(media.ArticlesDir(s.options.MediaDir), smaller(big, "-1024.jpeg"))); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Темы: новых 0, обновлено 1, без изменений 1", "Темы: новых 0, обновлено 0, без изменений 2"} {
		if report := s.run(); !strings.Contains(report, want) {
			t.Errorf("no %q in the report:\n%s", want, report)
		}
		expect(t, "state", s.state(), state)
		expect(t, "files", strings.Join(s.files(), " "), files)
	}
}

func TestImportStopsAtLargeCover(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	apptest.Register(t, s.address, "Владелец")
	s.exec(forum)
	s.exec("UPDATE " + s.options.Schema + ".posts SET post_content = 'Текст' WHERE id = 5")
	s.run()

	// The thumbnail is already there, so only the large cover needs the original, which has a size but no end.
	content := encodeImage(t, 2000, 1000, "jpeg")
	name := media.Name(content, "jpeg")
	large := smaller(name, "-1024.jpeg")
	if err := os.Remove(filepath.Join(media.ArticlesDir(s.options.MediaDir), large)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.options.FilesDir, name), content[:len(content)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	s.exec("UPDATE topics SET cover_large = NULL, title = 'x' WHERE wordpress_id = 5")
	state, files := s.state(), strings.Join(s.files(), " ")
	if _, err := wordpress.Import(t.Context(), s.pool, s.options); err == nil || !strings.Contains(err.Error(), "resize "+name) {
		t.Errorf("error %v, want an error with the large cover", err)
	}
	expect(t, "state", s.state(), state)
	expect(t, "files", strings.Join(s.files(), " "), files)
}

func smaller(name, end string) string {
	hash, _, _ := strings.Cut(name, ".")
	return hash + end
}
