# Topics and the import of the old forum

## Overview

The channels get topics and posts, which people can read. Then the old phpBB forum of the club is imported: 26 forums, about 7,000 topics and 116,000 posts from 2007 to 2016. Nobody can write yet. New topics and replies in Markdown are a later stage.

The work is done when a person opens a channel, opens an old topic, reads it to the end without a click on a page number, and follows an old internal link to the correct post. A second import must change no address and make no copies.

## Context

- The visual reference for a topic is `/demo/forum/t/1294/`. Its sources are `internal/demo/topic-*.html` and `static/demo/topic.css`. The reference for a topic list is `renderTopics` in `static/demo/home.js` and the `.topic` rules in `static/demo/home.css`. Do not change the demo.
- The reference for the automatic page loading is the older Django site, in `../django`: `apps/forum/templates/forum/topic.html` and `forum-scroll.js`. It uses htmx. This site does not use it yet, but it is permitted here.
- The older importer is in `../django/apps/forum_import`, with tests. Use it as a list of known problems, not as a design. It has errors: it imports moved topics as empty topics, it does not filter unapproved posts, and it reads a tag without the BBCode UID as a real tag.
- The source is phpBB 3.0.12 in a local MySQL container, `infra-phpbb_db-1`, database `phpbb`, user and password `dev`, tables `vu2_*`. The dump is `../django/scratch/2022-12-01-mysql/forum.gz`. The source does not change any more.
- phpBB keeps text with HTML entities already in it. Links and smilies are HTML between comment markers such as `<!-- m -->`, `<!-- l -->`, `<!-- s -->` and `<!-- ia0 -->`. Each real BBCode tag has the `bbcode_uid` of its post: `[b:2jmasreg]`.
- The Content-Security-Policy blocks inline styles, inline scripts and everything from other servers. About 9,000 posts have `[img]` tags, most of them with addresses on other servers.
- The access condition for channels is `visible` in `internal/channels/store.go`.
- `internal/clubtime` gives the time zone of the club and the date formats. The production image has no time zone database and no shell.
- The migrations `001` to `004` are already applied. Tests run in a temporary PostgreSQL schema.
- The site is almost empty. The local database of the developer has two users (ID 2 is the owner `alff0x1f`), one channel («Невело ТУРИЗМ», ID 1) and one group («Орг»). In the old forum, ID 2 is a different user, and `alff0x1f` has the ID 1279. For checks, use a separate database or schema. Do not run a real import into the data of the developer.

## Rules

### Data

- A topic has a channel, a title, a pinned mark, a closed mark and its posts. The first post of a topic is the leader. All other posts are comments. A topic always has a leader.
- The order of posts in a topic is the ID. In the old data, this order is the same as the order of time for all posts.
- A post has ready HTML and a Markdown source. The source is empty for an imported post, and such a post can never be edited.
- A post has an author from `users`, or only the name of a guest.
- Users, topics and posts have a unique `phpbb_id`, which is empty for records that have no original. Channels do not have it. A separate table connects each old forum to a channel, because two old forums can later point to one channel.
- Imported users, channels, topics and posts keep their old ID as the ID on this site. The origin is also recorded: in `phpbb_id`, and for channels in the table of old forums.
- New records of this site get IDs after the largest old ID of the source, skipped records included: users 5310, channels 35, topics 8818, posts 122362. Thus an old ID never points to a new record.
- After the first import, an ID never changes.
- A user has an email, which can be empty. It is for a later stage, when old authors get access to their accounts. The same email can belong to more than one user, because four old accounts repeat one. No page, log or report shows it, the admin pages included (my choice).

### Users without a password

- An imported author is a user without a password. The person cannot log in. The login form gives the same answer, in about the same time, as for an incorrect password.
- Registration with the nickname of an imported author gives the usual message that the nickname is taken.
- The list in `/admin/` marks such users «Со старого форума» (my choice).
- After the first import, nothing connects an old author to an account automatically. Registration is open, so the person can be a stranger.

### Access

- A topic and its posts have the access of their channel. If a person cannot see the channel, the topic, the post address and the old address all give 404. The title must not show anywhere.
- An unknown topic, an unknown post, an incorrect page number and a page after the last one give 404.

### Pages

| Address | Page |
|---|---|
| `GET /channels/12/` | The channel with its topics, 25 on a page |
| `GET /topics/345/` | The topic, with 20 comments on a page |
| `GET /posts/6789/` | Redirect to the correct page of the topic, at this post |
| `GET /forum/viewtopic.php`, `GET /forum/viewforum.php` | Redirect from an old phpBB address |

**Channel page**

- The topic list replaces «Тем пока нет.», which stays for an empty channel.
- Pinned topics are first. The others are in the order of the latest post, new ones first.
- A row has the initials of the author, the title, the author of the latest post, its date and the number of comments. Pinned and closed topics have a mark with a text for screen readers.
- The bookmark, the unread marks, the search and the tabs of the demo are not in this plan.

**Topic page**

- The leader looks like an article: author, date, the title as the page heading, then the text in a larger size. The leader is at the top of every page of the topic, as in the demo, and is not in the count of comments.
- Below it is the head «101 комментарий» with the page numbers and «В конец». The head stays at the top of the window during scroll. The word has the correct Russian form for the number. With no comments, the page shows «Комментариев пока нет.» (my choice).
- A comment has the initials, the name, the date and time, its number in the topic («#21») and the text. The number is a link to `/posts/…/`.
- The page numbers show the first two, the last two and two on each side of the open page. Gaps show «…».
- A closed topic shows «Тема закрыта» (my choice).
- The buttons «Комментировать» and «Ответить» and the list of participants from the demo are not in this plan.
- Dates are in the time zone of the club and always have the year.
- Avatars are initials only, because the avatar files come with the attachments in the next stage.

**Automatic loading**, for topics and for topic lists

- When the reader comes near the end, the next page loads and appears below. This continues to the last page.
- The page numbers mark the page that is on the screen now.
- The address in the browser follows this page, without new entries in the history (my choice). Thus a reload or a return from another page opens near the same place.
- A page opened in the middle loads only the pages after it. The page numbers lead to the earlier ones.
- If loading fails, the usual link «Дальше» stays and works. All pages also work without JavaScript through this link.
- No post appears two times, also when the reader scrolls fast.
- Use htmx if it makes the work simpler. Its file must be in `static/js`, and it must work with the present Content-Security-Policy.

### Raw copy

- The copy is a PostgreSQL schema with the name `phpbb`, next to the site tables. Its tables have the phpBB names without `vu2_`: `forums`, `topics`, `posts`, `users`, `attachments`, `smilies`, `poll_options`. The columns keep their names and values.
- A command in the repository makes it from the MySQL container and can replace an older copy. The site migrations do not make this schema. The site works without it.
- Copy the emails of the users. Never copy passwords, IP addresses, private messages, attachments of private messages or votes of persons.
- The copy includes the attachment records and the polls, so that later stages do not need MySQL.

### Import

- The importer is a separate command. It needs only PostgreSQL and must be in the production image. The site can run at the same time.
- One import is one transaction: all or nothing. Two imports cannot run together.
- A trial mode does the full work, prints the report and saves nothing.
- The importer stops with a clear message if there is no owner, because the first user of the site becomes the owner.

**Users**

- Import only the authors of imported posts, with their registration date and the role of a usual member.
- Each old author keeps the same nickname.
- At the first import, an account of this site with the same nickname, without regard to letter case, is the same person. It becomes the old author: it gets the old ID, `phpbb_id`, the email and the old registration date (my choice). It keeps its password, role, sessions, events, groups and menu.
- If a different account has the ID of an old author, that account moves to a new free ID with all its data.
- The report lists each connected and each moved account, so that a person can check them in the trial mode. Later imports use only `phpbb_id`, never the nickname.
- A connection of an old author to an account with a different nickname is not in this plan.

**Channels**

- Each forum with `forum_type = 1` becomes a channel, nested forums included. The five categories are not imported.
- At the first import, a forum uses an existing channel with the same name, without regard to letter case. That channel gets the old ID, and its name, description, order, audience and menu settings do not change. Another channel that has the ID of an old forum moves to a new free ID. If there is no such channel, the importer makes one with the name and description of the forum, for all people. New channels go after the existing ones, in the order `left_id`.
- The forums 19, 25, 32, 33 and 35 were closed («Орг», «Приват», «Снежинка», «#1000velov», «Велодетство»). Their new channels are hidden. If such a forum finds an existing channel that is not hidden and is open to all people or to all members, the importer stops and changes nothing. Closed topics must never become open.
- Later imports use the saved connection, not the name, and never change a channel.

**Topics and posts**

- Do not import: the 16 moved topics (`topic_status = 2`), topics without posts, and unapproved topics and posts. An old address of a moved topic leads to the topic in `topic_moved_id`.
- `topic_type` 1 and 2 give a pinned topic. `topic_status` 1 gives a closed topic.
- A guest post keeps its name. Without a name it shows «Гость».
- A later import updates the title, the authors, the dates and the HTML. It does not change the channel, the pinned mark or the closed mark, because admins will change them on this site.

### Text of the old posts

- All text of the source is escaped. The HTML of a post has only tags and classes that the converter writes itself. Links go only to `http`, `https` and `mailto`.
- Only a tag with the UID of the post is a tag. All other square brackets are text. An unclosed or unknown tag never loses text.
- These tags keep their meaning: `b`, `i`, `u`, `del`, `center`, `code`, `list` with its items, `quote` with the name of the author, `url`, `email`, and `spoiler` as a block that opens without JavaScript.
- `size` gives only two classes, small and large (my choice). `color` is dropped and its text stays (my choice).
- An image from another server is a link to it with the text «Изображение» and the name of the server (my choice). The site must not load it.
- `youtube`, `vimeo`, `picasa`, `gmap`, `vk` and the other media tags are links to the source page (my choice).
- The smilies are images from `static`. The files are in `../django/media/forum/smilies`; take only those in the `smilies` table. The code of the smiley is the text for screen readers.
- An attachment shows «Вложение: » and the name of its file, at its place in the text. Attachments without a place are at the end of the post. There is no link until the next stage.

**Internal links**

- The hosts are `veloufa.ru`, `www.veloufa.ru` and `forum.veloufa.ru`, with or without `/forum`. Only `viewtopic.php` and `viewforum.php` are internal. A `viewtopic.php` of another site stays as it is.
- The most exact target wins: the post from `#p123` or `p=123`, then the post from `t` with `start`, then the topic from `t`, then the channel from `f`. `start=30` means the post number 31 of the topic, the leader included.
- A link becomes `/posts/…/`, `/topics/…/` or `/channels/…/`. If the text of the link is its address, the text changes too.
- A link without a target stays as it was and goes into the report.
- The old addresses on this site use the same rules, through a temporary redirect.

### Report

It shows the numbers of new, updated and skipped records with the reasons, connected and moved accounts, forums that use an existing channel, unknown tags, internal links without a target, and the topics with polls. Each problem has the old post or topic ID. The report has titles from closed forums, so it must not be in the repository. Tests use invented data, not real posts.

### Out of scope

New topics, replies, editing, moving and deletion. Attachment files and avatars. Polls. Search in posts. Participants, unread marks and bookmarks. Private messages. The addresses of the Django site.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done. The tests must not need MySQL or the real copy.

## Tasks

### Task 1: Topics and posts for reading

This task adds the tables, the topic list in the channel, the topic page and the post address, all without JavaScript. The rules "Data", "Users without a password", "Access" and "Pages" apply, without the automatic loading and the old addresses.

- [x] a channel shows its topics in the correct order, and a topic shows the leader on every page and the numbered comments
- [x] `/posts/…/` opens the correct page for the leader, for the comments 20 and 21 and for the last one
- [x] a guest, a member, a group member and an admin get the correct answer for a topic and a post of an open, closed and hidden channel
- [x] a user without a password cannot log in, and their nickname cannot be registered
- [x] the pages are checked in a browser at widths of 375, 800 and 1440 pixels, against the demo and without horizontal scroll

### Task 2: Automatic loading

This task adds the script for the topic page and the topic list. The rules "Automatic loading" apply.

- [x] in a browser, a topic of more than five pages loads to its end, and no post is missing or repeated
- [x] the marked page number and the address follow the scroll in both directions, and a reload opens the same page
- [x] with JavaScript off, and after a failed request, «Дальше» opens the next page

### Task 3: Raw copy

This task adds the command that makes the `phpbb` schema from MySQL. The rules "Raw copy" apply. The README explains it.

- [x] the copy has 115,954 posts and 7,043 topics, and Russian text and line ends are the same as in the source
- [x] a second run replaces the copy
- [x] the copy has the emails, and no password, IP address or private message

### Task 4: Conversion of the old text

This task adds the converter from a phpBB post to HTML and the smilies. The rules "Text of the old posts" apply. The converter gets the targets of the internal links from its caller.

- [ ] each tag, marker and type of internal link in the rules has a test, broken and nested tags included
- [ ] text with HTML, `javascript:` links and quotes in attributes cannot add a tag or an attribute
- [ ] the converter handles all posts of the real copy without a failure, and no UID or phpBB marker stays in the result

### Task 5: Import and old addresses

This task adds the importer, the report and the old addresses. The rules "Import", "Report" and "Internal links" apply. The README explains the import, the trial mode, the accounts with the same nickname and the use on production.

- [ ] an import of the real copy into a separate database finishes in less than five minutes, and the numbers in the report agree with the source
- [ ] a second import adds nothing, keeps all IDs and keeps a changed channel, pinned mark and closed mark of a topic
- [ ] the importer stops without changes if a closed forum finds an open channel, or if there is no owner
- [ ] imported records have their old IDs, new records get IDs after them, and `alff0x1f` stays the owner, can log in with the same password and has the old posts
- [ ] accounts and channels that move to another ID keep all their data
- [ ] the old addresses lead to the correct post, topic or channel, and closed ones give 404
- [ ] on the real data, the largest topic (1,184 posts) and the largest channel (2,100 topics) open in less than 200 ms on each page

## Post-Completion

- Make a second copy of `forum.gz` and `../django/media/forum` before the real import.
- Run the trial import on the local site, read the report, then run the real one. Check the list of connected accounts: `alff0x1f` must be in it, and nobody that you do not know.
- Read some long topics, and topics with quotes, lists and spoilers.
- For production: register `alff0x1f` first, so that it is the owner. Do the import before other people register, because a stranger with an old nickname would get the old posts and the email of that person.
- The `phpbb` schema and its dumps have emails. Keep them private.
- Then make a backup, move the `phpbb` schema with a PostgreSQL dump, then run the trial and the real import.
- Make the groups for the five hidden channels, set their audience, then show them. Do not use «Только участники», because registration is open.
- Before the stage with replies, decide if the old topics of the two «барахолка» channels must be closed.
