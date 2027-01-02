package phpbb_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alff0x1f/tk-sputnik.org/internal/apptest"
	"github.com/alff0x1f/tk-sputnik.org/internal/media"
	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

// gifImage has one pixel.
const gifImage = "47494638396101000100800000000000ffffff21f90401000000002c00000000010001000002024401003b"

// oldForum has invented data. The user 2 is not the owner of the site, who has the ID 40 there.
const oldForum = `
CREATE TABLE forums (forum_id bigint, left_id bigint, forum_type bigint, forum_name text, forum_desc text);
INSERT INTO forums VALUES (20, 1, 0, 'Категория', ''), (3, 2, 1, 'Походы', 'Старое &quot;описание&quot;'), (2, 4, 1, 'Вода &amp; лёд', '«Реки»'),
	(19, 3, 1, 'Орг', 'Кухня'), (7, 5, 1, 'Пустой', '');
CREATE TABLE topics (topic_id bigint, forum_id bigint, topic_title text, topic_type bigint, topic_status bigint, topic_approved bigint,
	poll_start bigint, topic_moved_id bigint);
INSERT INTO topics VALUES (10, 3, 'Река &lt;Инзер&gt;', 0, 0, 1, 0, 0), (11, 3, 'Правила', 1, 1, 1, 5, 0), (12, 19, 'Секрет', 2, 0, 1, 0, 0),
	(13, 2, 'Река &lt;Инзер&gt;', 0, 2, 1, 0, 14), (14, 2, 'Уже не там', 0, 2, 1, 0, 10), (15, 3, 'Без постов', 0, 0, 1, 0, 0),
	(16, 3, 'Спам', 0, 0, 0, 0, 0), (17, 2, 'Ушла в никуда', 0, 2, 1, 0, 99);
CREATE TABLE users (user_id bigint, username text, user_email text, user_regdate bigint, user_avatar_type bigint);
INSERT INTO users VALUES (1, 'Anonymous', '', 0, 0), (2, 'Анна&amp;Ко', 'same@example.com', 1200000000, 1), (3, 'Борис', 'same@example.com', 1200000000, 2),
	(40, 'Владелец', 'owner@example.com', 1200000000, 1), (41, 'Молчун', 'silent@example.com', 1200000000, 1), (90, 'Спамер', '', 1200000000, 0);
CREATE TABLE avatars (user_id bigint, image bytea);
INSERT INTO avatars VALUES (2, decode('` + gifImage + `', 'hex')), (40, decode('` + gifImage + `', 'hex')), (3, ''), (41, 'x');
CREATE TABLE posts (post_id bigint, topic_id bigint, poster_id bigint, post_username text, post_time bigint, post_approved bigint, post_text text, bbcode_uid text);
INSERT INTO posts VALUES
	(100, 10, 40, '', 1276284600, 1, '[b:u1]Идём[/b:u1] <!-- m --><a class="postlink" href="http://veloufa.ru/forum/viewtopic.php?t=13&amp;start=2">http://veloufa.ru/forum/viewtopic.php?t=13&amp;start=2</a><!-- m -->', 'u1'),
	(101, 10, 2, '', 1276284700, 1, '[url=http://veloufa.ru/forum/viewforum.php?f=3:u2]тут[/url:u2] [url=http://veloufa.ru/forum/viewtopic.php?t=16:u2]там[/url:u2] [foo:u2]', 'u2'),
	(102, 10, 1, 'Гость &lt;1&gt;', 1276284800, 1, 'Привет', ''), (103, 11, 1, '', 1276284900, 1, 'Правила', ''),
	(104, 12, 3, '', 1276285000, 1, 'Тайна', ''), (105, 12, 40, '', 1276285100, 1, 'Ответ', ''),
	(106, 16, 90, '', 1276285200, 0, 'Спам', ''), (107, 10, 90, '', 1276285300, 0, 'Спам', '');
CREATE TABLE attachments (attach_id bigint, post_msg_id bigint, in_message bigint, is_orphan bigint, real_filename text,
	physical_filename text, extension text, attach_comment text);
INSERT INTO attachments VALUES (1, 102, 0, 0, 'трек &amp; карта.gpx', '2_track', 'gpx', ''),
	(2, 102, 1, 0, 'личное.jpg', '2_private', 'jpg', ''), (3, 102, 0, 1, 'черновик.jpg', '2_draft', 'jpg', '');
CREATE TABLE images (address text PRIMARY KEY, name text NOT NULL);
CREATE TABLE smilies (smiley_id bigint);
CREATE TABLE poll_options (topic_id bigint)`

type site struct {
	t       *testing.T
	pool    *pgxpool.Pool
	address string
	copy    string
	media   string
	old     string
	images  string
}

func startSite(t *testing.T) site {
	t.Helper()
	mediaDir := t.TempDir()
	pool, address := apptest.StartWithMedia(t, mediaDir)
	s := site{t, pool, address, queryText(t, pool, "SELECT current_schema() || '_copy'"), mediaDir, t.TempDir(), t.TempDir()}
	s.exec("CREATE SCHEMA " + s.copy)
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP SCHEMA "+s.copy+" CASCADE") })
	s.exec("SET LOCAL search_path = " + s.copy + ";" + oldForum)
	s.addFile("2_track", []byte("<gpx/>"))
	s.addPicture("http://no.post.example/a.gif", media.Name(gifContent(t), "gif"), gifContent(t))
	return s
}

func (s site) exec(query string, args ...any) {
	s.t.Helper()
	if _, err := s.pool.Exec(s.t.Context(), query, args...); err != nil {
		s.t.Fatal(err)
	}
}

// addFile puts a file into the directory of the old attachments.
func (s site) addFile(name string, content []byte) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.old, name), content, 0o600); err != nil {
		s.t.Fatal(err)
	}
}

// addPicture adds a downloaded picture.
func (s site) addPicture(address, name string, content []byte) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.images, name), content, 0o600); err != nil {
		s.t.Fatal(err)
	}
	s.exec("INSERT INTO "+s.copy+".images VALUES ($1, $2)", address, name)
}

func (s site) options(trial bool) phpbb.Options {
	return phpbb.Options{Schema: s.copy, FilesDir: s.old, ImagesDir: s.images, MediaDir: s.media, Trial: trial}
}

func (s site) run(trial bool) string {
	s.t.Helper()
	report, err := phpbb.Import(s.t.Context(), s.pool, s.options(trial))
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
	for _, table := range []string{"users", "channels", "topics", "posts", "phpbb_forums", "phpbb_moved_topics", "sessions", "events",
		"event_people", "group_members", "channel_menu_choices"} {
		parts = append(parts, table+": "+queryText(s.t, s.pool, "SELECT string_agg(x::text, E'\n' ORDER BY x::text) FROM "+table+" x"))
	}
	for _, table := range []string{"users", "channels", "topics", "posts"} {
		parts = append(parts, queryText(s.t, s.pool, "SELECT last_value + is_called::int FROM "+table+"_id_seq"))
	}
	return strings.Join(parts, "\n")
}

// files is the list of the files in the media directory.
func (s site) files() string {
	s.t.Helper()
	var names []string
	if err := fs.WalkDir(os.DirFS(s.media), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			names = append(names, path)
		}
		return err
	}); err != nil {
		s.t.Fatal(err)
	}
	return strings.Join(names, " ")
}

func (s site) expectError(name, want string) {
	s.t.Helper()
	before := s.state()
	if _, err := phpbb.Import(s.t.Context(), s.pool, s.options(false)); err == nil || !strings.Contains(err.Error(), want) {
		s.t.Errorf("%s: error %v, want %q", name, err, want)
	}
	expect(s.t, name+" changes the data", s.state(), before)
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
	// The order of registration gives the IDs 1 to 4. Two of them are the IDs of old authors.
	owner := apptest.Register(t, s.address, "влаДелец")
	stranger := apptest.Register(t, s.address, "Чужой")
	apptest.Register(t, s.address, "Третий")
	s.exec("INSERT INTO groups (name) VALUES ('Орг')")
	s.exec("INSERT INTO group_members VALUES (1, 1), (1, 2)")
	s.exec(`INSERT INTO channels (name, description, position, audience) VALUES ('поХоды', 'Новое описание', 2, 'members'), ('Наш', '', 1, 'all')`)
	s.exec("INSERT INTO channel_menu_choices VALUES (1, 1, true), (2, 2, false)")
	s.exec(`INSERT INTO events (author_id, type, title, place, description, starts_on, ends_on, members_only)
		VALUES (2, 'hike', 'Таганай', 'Вокзал', '', '2027-01-01', '2027-01-01', false)`)
	s.exec("INSERT INTO event_people VALUES (1, 1), (1, 2)")

	track := media.Name([]byte("<gpx/>"), "gpx")
	before := s.state()
	trial := s.run(true)
	expect(t, "a trial changes the data", s.state(), before)
	expect(t, "files after a trial", s.files(), "")
	report := s.run(false)
	expect(t, "report of the trial", trial, report)
	expect(t, "report", report, `Пользователи: новых 2, обновлено 1, без изменений 0
Аватарки: новых 2, обновлено 0, без изменений 0
Каналы: новых 3, обновлено 0, без изменений 1
Темы: новых 3, обновлено 0, без изменений 0
Посты: новых 6, обновлено 0, без изменений 0

Пропущены темы (перенесена в другой форум, старый адрес ведёт на новую тему): 3
  13, 14, 17

Пропущены темы (нет постов): 1
  15

Пропущены темы (не проверено модератором): 1
  16

Пропущены посты (не проверено модератором): 2
  106, 107

Аккаунты сайта, которые стали старыми авторами: 1
  Владелец: 1 → 40

Аккаунты сайта, которые получили другой ID: 2
  Чужой: 2 → 91
  Третий: 3 → 92

Форумы, которые используют канал сайта: 1
  Походы: 1 → 3

Каналы сайта, которые получили другой ID: 1
  Наш: 2 → 21

Неизвестные теги: 1
  пост 101: foo

Внутренние ссылки без цели: 1
  пост 101: http://veloufa.ru/forum/viewtopic.php?t=16

Темы с опросами: 1
  тема 11: Правила

Перенесённые темы без новой темы: 17

Пользователи, у которых файл аватарки потерян или повреждён: 1
  3
`)

	s.expectQuery("users", "SELECT string_agg(concat_ws(' ', id, phpbb_id, username, role, email, password_hash IS NULL, extract(epoch FROM created_at)::int = 1200000000), E'\\n' ORDER BY id) FROM users",
		`2 2 Анна&Ко member same@example.com t t
3 3 Борис member same@example.com t t
40 40 Владелец owner owner@example.com f t
91 Чужой member f f
92 Третий member f f`)
	s.expectQuery("avatars", "SELECT string_agg(id::text, ' ' ORDER BY id) FROM users WHERE avatar IS NOT NULL", "2 40")
	s.expectQuery("data of the accounts", `SELECT concat_ws(' ', (SELECT string_agg(user_id::text, ',' ORDER BY user_id) FROM sessions),
		(SELECT string_agg(user_id::text, ',' ORDER BY user_id) FROM group_members), (SELECT author_id FROM events),
		(SELECT string_agg(user_id::text, ',' ORDER BY user_id) FROM event_people),
		(SELECT string_agg(user_id || '-' || channel_id || '-' || in_menu, ',' ORDER BY user_id) FROM channel_menu_choices))`,
		"40,91,92 40,91 91 40,91 40-3-true,91-21-false")
	s.expectQuery("channels", "SELECT string_agg(concat_ws(' ', id, name, description, audience, hidden_at IS NOT NULL), E'\\n' ORDER BY position) FROM channels",
		`21 Наш  all f
3 поХоды Новое описание members f
19 Орг Кухня all t
2 Вода & лёд «Реки» all f
7 Пустой  all f`)
	s.expectLastPosts("last posts")
	s.expectQuery("channels in the menu by default", "SELECT count(*) FROM channels WHERE in_menu", "0")
	s.expectQuery("topics", "SELECT string_agg(concat_ws(' ', id, phpbb_id, channel_id, title, pinned, closed), E'\\n' ORDER BY id) FROM topics",
		"10 10 3 Река <Инзер> f f\n11 11 3 Правила t t\n12 12 19 Секрет t f")
	s.expectQuery("posts", "SELECT string_agg(concat_ws(' ', id, phpbb_id, topic_id, author_id, guest_name, extract(epoch FROM created_at)::int, source IS NULL), E'\\n' ORDER BY id) FROM posts",
		`100 100 10 40 1276284600 t
101 101 10 2 1276284700 t
102 102 10 Гость <1> 1276284800 t
103 103 11  1276284900 t
104 104 12 3 1276285000 t
105 105 12 40 1276285100 t`)
	s.expectQuery("links", "SELECT string_agg(html, E'\\n' ORDER BY id) FROM posts WHERE id <= 102",
		`<b>Идём</b> <a href="/posts/102/">/posts/102/</a>
<a href="/channels/3/">тут</a> <a href="http://veloufa.ru/forum/viewtopic.php?t=16" rel="nofollow ugc">там</a> [foo][/foo]
Привет<ul class="post-files"><li><a href="/forum-files/`+track+`" download="трек &amp; карта.gpx">трек &amp; карта.gpx</a> · 1 КБ</li></ul>`)

	s.expectQuery("excerpts", "SELECT string_agg(excerpt, E'\\n' ORDER BY id) FROM posts WHERE id <= 102",
		"Идём /posts/102/\nтут там [foo][/foo]\nПривет трек & карта.gpx · 1 КБ")

	if resp, body := owner.Get("/admin/users/"); resp.StatusCode != http.StatusOK || strings.Contains(body, "example.com") {
		t.Errorf("list of users: status %d, or it shows an email", resp.StatusCode)
	}
	if _, body := stranger.Get("/events/1/"); !strings.Contains(body, "Чужой") {
		t.Error("the moved account lost its session or event")
	}
	file := queryText(t, s.pool, "SELECT avatar FROM users WHERE id = 40")
	address := "/avatars/" + file
	expect(t, "files", s.files(), "avatars/"+file+" forum/"+track)
	guest := apptest.NewBrowser(t, s.address)
	resp, body := guest.Get(address)
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/gif" || hex.EncodeToString([]byte(body)) != gifImage {
		t.Errorf("avatar: status %d, type %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	for _, unknown := range []string{"/avatars/", "/avatars/x", "/avatars/%00", "/avatars/..%2Fsecret", "/avatars/" + strings.Repeat("0", 64) + ".gif"} {
		if resp, _ := guest.Get(unknown); resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status %d", unknown, resp.StatusCode)
		}
	}
	// The user 40 is the owner. In the topic 10 they wrote the leader, and the user 2 with the same image wrote a comment.
	// The field for a new comment shows the owner too.
	for page, want := range map[string]int{"/channels/3/": 2, "/topics/10/": 4, "/profile/": 2, "/events/1/": 2} {
		if _, body := owner.Get(page); strings.Count(body, address) != want {
			t.Errorf("%s shows %d avatars, want %d", page, strings.Count(body, address), want)
		}
	}
	login := apptest.NewBrowser(t, s.address)
	if resp, _ := login.Post("/login/", s.address, apptest.Credentials("Владелец", "long password")); resp.StatusCode != http.StatusNoContent {
		t.Errorf("login of the owner: status %d", resp.StatusCode)
	}
	if resp, _ := login.Post("/register/", s.address, apptest.Credentials("борис", "long password")); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("registration with the nickname of an old author: status %d", resp.StatusCode)
	}
	apptest.Register(t, s.address, "Новый")
	s.exec("INSERT INTO channels (name, description, position, audience) VALUES ('Новый', '', 99, 'all')")
	s.exec("WITH t AS (INSERT INTO topics (channel_id, title) VALUES (3, 'Новая') RETURNING id) INSERT INTO posts (topic_id, author_id, html, source) SELECT id, 40, 'x', 'x' FROM t")
	s.expectQuery("new IDs", `SELECT concat_ws(' ', (SELECT max(id) > 92 FROM users), (SELECT max(id) FROM channels), (SELECT max(id) FROM topics), (SELECT max(id) FROM posts))`,
		"t 22 18 108")

	s.exec("UPDATE topics SET pinned = false, closed = false, channel_id = 21, archived_at = '2027-01-01', deleted_at = '2027-01-02', deleted_by = 40 WHERE id = 11")
	s.exec("UPDATE channels SET name = 'Вода', audience = 'members', position = 50, in_menu = true WHERE id = 2")
	s.exec("UPDATE channels SET name = 'Борис' WHERE id = 7")
	before = s.state()
	report = s.run(false)
	expect(t, "a second import changes the data", s.state(), before)
	s.expectLastPosts("last posts after the second import")
	expect(t, "second report", strings.Split(report, "\n\n")[0], `Пользователи: новых 0, обновлено 0, без изменений 3
Аватарки: новых 0, обновлено 0, без изменений 2
Каналы: новых 0, обновлено 0, без изменений 4
Темы: новых 0, обновлено 0, без изменений 3
Посты: новых 0, обновлено 0, без изменений 6`)

	s.exec("UPDATE posts SET excerpt = '' WHERE phpbb_id IS NOT NULL")
	report = s.run(false)
	expect(t, "an import does not restore the excerpts", s.state(), before)
	expect(t, "report with excerpts", strings.Split(report, "\n")[4], "Посты: новых 0, обновлено 6, без изменений 0")

	if err := os.RemoveAll(s.media + "/avatars"); err != nil {
		t.Fatal(err)
	}
	s.run(false)
	expect(t, "lost file after an import", s.files(), "avatars/"+file+" forum/"+track)

	s.exec("UPDATE users SET avatar = CASE id WHEN 40 THEN 'new.png' END WHERE id IN (2, 40)")
	s.run(false)
	s.expectQuery("avatars after a change", "SELECT string_agg(avatar, ' ' ORDER BY id) FROM users", file+" new.png")

	s.exec("UPDATE " + s.copy + ".topics SET topic_title = 'Новые правила' WHERE topic_id = 11")
	s.exec("UPDATE " + s.copy + ".posts SET post_text = 'Правка', poster_id = 2, post_time = 1276284901 WHERE post_id = 103")
	report = s.run(false)
	expect(t, "report after a change", strings.Join(strings.Split(report, "\n")[3:5], "\n"),
		"Темы: новых 0, обновлено 1, без изменений 2\nПосты: новых 0, обновлено 1, без изменений 5")
	s.expectQuery("changed topic", "SELECT concat_ws(' ', title, pinned, closed, channel_id, archived_at::date, deleted_at::date, deleted_by) FROM topics WHERE id = 11",
		"Новые правила f f 21 2027-01-01 2027-01-02 40")
	s.expectLastPosts("last posts after a change")
	s.expectQuery("changed post", "SELECT concat_ws(' ', html, author_id, guest_name IS NULL, extract(epoch FROM created_at)::int) FROM posts WHERE id = 103", "Правка 2 t 1276284901")
}

func TestOldAddresses(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	owner := apptest.Register(t, s.address, "owner")
	s.run(false)
	guest := apptest.NewBrowser(t, s.address)
	for query, want := range map[string]string{
		"viewtopic.php?p=102":                    "/topics/10/#post-102",
		"viewtopic.php?f=3&t=10&p=101":           "/topics/10/#post-101",
		"viewtopic.php?t=10&start=1":             "/topics/10/#post-101",
		"viewtopic.php?t=13&start=1":             "/topics/10/#post-101",
		"viewtopic.php?t=10&start=60":            "/topics/10/",
		"viewtopic.php?f=3&t=10&sid=x":           "/topics/10/",
		"viewtopic.php?t=13":                     "/topics/10/",
		"viewtopic.php?t=10&p=106":               "/topics/10/",
		"viewtopic.php?f=3&t=16":                 "/channels/3/",
		"viewforum.php?f=2&start=50":             "/channels/2/",
		"viewtopic.php?t=16":                     "",
		"viewtopic.php?t=17":                     "",
		"viewtopic.php?t=x":                      "",
		"viewtopic.php":                          "",
		"viewforum.php?f=20":                     "",
		"viewforum.php?f=19":                     "",
		"viewtopic.php?t=12":                     "",
		"viewtopic.php?p=104":                    "",
		"viewtopic.php?f=3&t=10&p=104":           "",
		"viewtopic.php?t=99999999999999999999":   "",
		"viewtopic.php?t=10&start=9999999999999": "/topics/10/",
		"memberlist.php":                         "",
	} {
		resp, body := guest.Get("/forum/" + query)
		if want == "" {
			if resp.StatusCode != http.StatusNotFound || strings.Contains(body, "Секрет") {
				t.Errorf("%s: status %d", query, resp.StatusCode)
			}
			continue
		}
		expect(t, query, strings.TrimPrefix(resp.URL.String(), s.address), want)
	}
	s.exec("UPDATE channels SET hidden_at = NULL, audience = 'members' WHERE id = 19")
	if resp, _ := owner.Get("/forum/viewtopic.php?p=105"); resp.URL.Path != "/topics/12/" {
		t.Errorf("a closed post opens %s for a member", resp.URL)
	}
	if resp, _ := guest.Get("/forum/viewtopic.php?p=105"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("a closed post for a guest: status %d", resp.StatusCode)
	}
}

func TestImportStops(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	s.expectError("no owner", "нет владельца")
	apptest.Register(t, s.address, "owner")

	s.exec("INSERT INTO groups (name) VALUES ('Орг')")
	s.exec("INSERT INTO channels (name, description, position, audience) VALUES ('орг', '', 1, 'all')")
	s.expectError("open channel", "«Орг»")
	s.exec("UPDATE channels SET audience = 'members'")
	s.expectError("channel for members", "«Орг»")

	tx, err := s.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "SELECT pg_advisory_xact_lock(7305128, hashtext(current_schema()))"); err != nil {
		t.Fatal(err)
	}
	s.expectError("two imports", "другой импорт")
	if err := tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}

	s.exec("UPDATE channels SET audience = 'group', group_id = 1")
	s.run(false)
	s.expectQuery("channel of a group", "SELECT concat_ws(' ', id, name, audience, hidden_at IS NULL) FROM channels WHERE id = 19", "19 орг group t")

	files := s.files()
	missing := s
	missing.old = filepath.Join(s.old, "missing")
	missing.expectError("no directory", "нет папки")
	missing.old = t.TempDir()
	s.exec("INSERT INTO " + s.copy + ".attachments VALUES (4, 102, 0, 0, 'x.exe', '2_exe', 'exe', '')")
	missing.expectError("empty directory", "нет ни одного вложения")
	expect(t, "files after an error", s.files(), files)

	missing = s
	missing.images = filepath.Join(s.images, "missing")
	missing.expectError("no directory of the pictures", "-images")
	s.exec("INSERT INTO " + s.copy + ".images VALUES ('http://i.example/a.png', 'lost.png')")
	s.expectError("one lost picture", "http://i.example/a.png")
	s.exec("DELETE FROM " + s.copy + ".images")
	s.expectError("no pictures", "phpbb-images")
	s.exec("DROP TABLE " + s.copy + ".images")
	s.expectError("no table of the pictures", "phpbb-images")
	expect(t, "files after an error with the pictures", s.files(), files)

	s.exec("DROP TABLE " + s.copy + ".avatars")
	s.expectError("no copy", "нет полной копии")
}

func TestImportPictures(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	apptest.Register(t, s.address, "Владелец")
	large, worse, small := pngImage(t, 800, 640), pngImage(t, 100, 80), pngImage(t, 40, 30)
	s.addPicture("http://i.example/full.png", pngName(large), large)
	s.addPicture("http://i.example/worse.png", pngName(worse), worse)
	s.addPicture("http://i.example/icon.png", pngName(small), small)
	s.exec("INSERT INTO " + s.copy + ".images VALUES ('http://i.example/deleted.gif', '" + media.Name(phpbb.FalseImage(), "gif") + "')")
	s.setPost(102, "[url=http://i.example/full.png:u1][img:u1]http://i.example/worse.png[/img:u1][/url:u1]")
	s.setPost(103, "Правила [img:u1]http://i.example/icon.png[/img:u1]")
	s.setPost(104, "[img:u1]http://i.example/deleted.gif[/img:u1][quote:u1][img:u1]http://dead.example/x.png[/img:u1][/quote:u1][img:u1]http://dead.example/x.png[/img:u1]")
	s.setPost(105, "[img:u1]http://a.example/images/mobile.png[/img:u1]")
	s.exec("DELETE FROM " + s.copy + ".attachments")

	before := s.state()
	trial := s.run(true)
	expect(t, "a trial changes the data", s.state(), before)
	expect(t, "files after a trial", s.files(), "")
	report := s.run(false)
	expect(t, "report of the trial", trial, report)
	_, lost, _ := strings.Cut(report, "Картинки с других сайтов без файла")
	lost, _, _ = strings.Cut(lost, "\n\n")
	expect(t, "lost pictures", lost, ": 2\n  пост 104: http://dead.example/x.png\n  пост 104: http://i.example/deleted.gif")

	original, little := pngName(large), pngName(small)
	preview := strings.TrimSuffix(original, ".png") + "-320.jpeg"
	s.expectQuery("posts", "SELECT string_agg(html, E'\\n' ORDER BY id) FROM posts WHERE id IN (102, 103, 105)",
		`<figure><a href="/forum-files/`+original+`"><img src="/forum-files/`+preview+`" width="400" height="320" alt="Изображение" loading="lazy"></a></figure>
Правила <img src="/forum-files/`+little+`" width="40" height="30" alt="Изображение" loading="lazy">
`)
	s.expectQuery("excerpts", "SELECT string_agg(excerpt, E'\\n' ORDER BY id) FROM posts WHERE id IN (102, 103, 105)", "Фото\nПравила\n")
	guest := apptest.NewBrowser(t, s.address)
	if resp, body := guest.Get("/forum-files/" + original); resp.StatusCode != http.StatusOK || body != string(large) {
		t.Errorf("original: status %d", resp.StatusCode)
	}
	if resp, body := guest.Get("/topics/10/"); resp.StatusCode != http.StatusOK || !strings.Contains(body, preview) || strings.Contains(body, "i.example") {
		t.Errorf("the topic does not show the picture from this site, status %d", resp.StatusCode)
	}

	state, files := s.state(), s.files()
	// Two pictures, one preview and two avatars with one content.
	expect(t, "count of files", fmt.Sprint(len(strings.Fields(files))), "4")
	report = s.run(false)
	expect(t, "a second import changes the data", s.state(), state)
	expect(t, "files after the second import", s.files(), files)
	expect(t, "second report", strings.Split(report, "\n")[4], "Посты: новых 0, обновлено 0, без изменений 6")

	if err := os.WriteFile(filepath.Join(s.images, original), large[:len(large)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	s.expectError("damaged picture", original)
}

func TestImportAttachments(t *testing.T) {
	t.Parallel()
	s := startSite(t)
	apptest.Register(t, s.address, "Владелец")
	encode := func(width, height int) []byte {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, width, height)), nil); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	large, small := encode(1600, 1200), encode(300, 200)
	s.addFile("5_large", large)
	s.addFile("5_small", small)
	s.addFile("5_empty", nil)
	s.addFile("5_damaged", large[:len(large)/2])
	s.addFile("5_exe", []byte("MZ"))
	if err := os.WriteFile(filepath.Join(filepath.Dir(s.old), "secret"), small, 0o600); err != nil {
		t.Fatal(err)
	}
	s.exec("INSERT INTO " + s.copy + `.attachments VALUES
		(11, 103, 0, 0, 'большое.png', '5_large', 'png', 'Подпись &amp;quot;раз&amp;quot;'), (12, 104, 0, 0, 'a.jpg', '5_small', 'jpg', ''), (13, 104, 0, 0, 'b.jpg', '5_large', 'jpg', ''),
		(14, 105, 0, 0, 'пусто.jpg', '5_empty', 'jpg', ''), (15, 105, 0, 0, 'битое.jpg', '5_damaged', 'jpg', ''), (16, 105, 0, 0, 'нет.zip', '5_missing', 'zip', ''),
		(17, 105, 0, 0, 'чужое.jpg', '../secret', 'jpg', ''), (18, 105, 0, 0, 'x.exe', '5_exe', 'exe', ''), (19, 106, 0, 0, 'спам.jpg', '5_missing', 'jpg', '')`)
	s.exec("UPDATE " + s.copy + `.posts SET post_text = '[attachment=0:u1]большое.png[/attachment:u1]', bbcode_uid = 'u1' WHERE post_id = 103`)
	s.exec("UPDATE " + s.copy + ".posts SET post_text = '' WHERE post_id = 104")

	before := s.state()
	trial := s.run(true)
	expect(t, "a trial changes the data", s.state(), before)
	expect(t, "files after a trial", s.files(), "")
	report := s.run(false)
	expect(t, "report of the trial", trial, report)
	_, lost, _ := strings.Cut(report, "Вложения без файла")
	lost, _, _ = strings.Cut(lost, "\n\n")
	expect(t, "lost files", lost, `: 4
  пост 105: битое.jpg (фото не читается)
  пост 105: нет.zip (нет файла)
  пост 105: пусто.jpg (пустой файл)
  пост 105: чужое.jpg (нет файла)`)

	original, little := media.Name(large, "jpeg"), media.Name(small, "jpeg")
	preview := strings.TrimSuffix(original, ".jpeg") + "-320.jpeg"
	img := func(name string, width, height int, alt string) string {
		return fmt.Sprintf(`<img src="/forum-files/%s" width="%d" height="%d" alt="%s" loading="lazy">`, name, width, height, alt)
	}
	s.expectQuery("posts", "SELECT string_agg(html, E'\\n' ORDER BY id) FROM posts WHERE id >= 103",
		`<figure><a href="/forum-files/`+original+`">`+img(preview, 427, 320, "большое.png")+`</a><figcaption>Подпись &#34;раз&#34;</figcaption></figure>
<div class="post-tiles"><a href="/forum-files/`+little+`">`+img(little, 300, 200, "a.jpg")+`</a><a href="/forum-files/`+original+`">`+img(preview, 427, 320, "b.jpg")+`</a></div>
Ответ<ul class="post-files"><li>Вложение: пусто.jpg (файл не сохранился)</li><li>Вложение: битое.jpg (файл не сохранился)</li><li>Вложение: нет.zip (файл не сохранился)</li>`+
			`<li>Вложение: чужое.jpg (файл не сохранился)</li><li>Вложение: x.exe</li></ul>`)
	s.expectQuery("excerpts", "SELECT string_agg(excerpt, E'\\n' ORDER BY id) FROM posts WHERE id IN (103, 104)", "Фото\nФото")

	guest := apptest.NewBrowser(t, s.address)
	resp, body := guest.Get("/forum-files/" + preview)
	if config, _, err := image.DecodeConfig(strings.NewReader(body)); err != nil || resp.StatusCode != http.StatusOK || config.Width != 427 || config.Height != 320 {
		t.Errorf("preview: status %d, %dx%d, error %v", resp.StatusCode, config.Width, config.Height, err)
	}
	if resp, body := guest.Get("/forum-files/" + original); resp.StatusCode != http.StatusOK || body != string(large) {
		t.Errorf("original: status %d", resp.StatusCode)
	}

	state, files := s.state(), s.files()
	expect(t, "count of files", fmt.Sprint(len(strings.Fields(files))), "5")
	kept := filepath.Join(media.ForumDir(s.media), original)
	info, err := os.Stat(kept)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(media.ForumDir(s.media), preview)); err != nil {
		t.Fatal(err)
	}
	report = s.run(false)
	expect(t, "a second import changes the data", s.state(), state)
	expect(t, "files after the second import", s.files(), files)
	expect(t, "second report", strings.Split(report, "\n")[4], "Посты: новых 0, обновлено 0, без изменений 6")
	if again, err := os.Stat(kept); err != nil || !os.SameFile(info, again) {
		t.Errorf("the second import makes an existing file again, error %v", err)
	}
}
