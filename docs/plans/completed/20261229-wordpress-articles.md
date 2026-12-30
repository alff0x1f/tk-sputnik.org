# Import of the WordPress articles

## Overview

The old club site veloufa.ru had 460 published posts from 2007 to 2018: trip reports, news, results and videos. This work imports them into the channels as topics, with their comments and images. Most become articles. A new page «Статьи» shows the articles of all channels.

The work is done when a person opens «Статьи», opens a report from 2010, sees its photos from this site, reads the comments and follows a link to the related forum topic. A second import must change no address and make no copies.

## Context

- The model for the two steps, the trial mode, the report and the tests is the phpBB import: `internal/phpbb`, `cmd/phpbb-copy`, `cmd/phpbb-import`, and its plan `docs/plans/completed/20261229-topics-and-import.md`.
- The source is the dump of 1 December 2022, `../django/scratch/2022-12-01-mysql/wordpress.gz` (MySQL, database `wordpress`, prefix `wp_`). The files are in `~/src/veloufa/www/wordpress/wp-content/uploads/`. The source does not change any more.
- There is an older dump of 3 August 2020, `~/src/veloufa/db-backup/wordpress.sql`. A comparison of all 19 tables found no more posts, pages, attachments or approved comments in it, so it is not necessary to merge the dumps. The old site is also in the archives `~/src/veloufa/wordpress.tar.gz` and `~/src/veloufa/wp-content.tar.gz`.
- Keep the dumps private. They have emails, password hashes and session data.
- `wp_posts` has 2,372 rows, because attachments, revisions and menu items are also there. `post_type` and `post_status` select the published posts and pages.
- `_wp_attached_file` in `wp_postmeta` gives the path of an attachment in the uploads directory. All 1,564 attachments have a file that is not empty: 1,545 images, 12 PDF, 6 Word documents and 1 KML.
- `home` and `siteurl` in the dump are `http://old.veloufa.ru`, but some addresses of attachments use `www.veloufa.ru`.
- The dump loads into `mysql:5.7` with an empty `sql_mode` and `utf8mb4`.
- The old addresses of posts are `/<post_name>/`. Hosts of the old site: `veloufa.ru`, `www.veloufa.ru`, `old.veloufa.ru`, `static.veloufa.ru`. The forum was at `/forum` and at `forum.veloufa.ru`. `internal/phpbb/links.go` reads the forum addresses.
- Of the 941 approved comments, 934 are on published posts. Four are on published pages, and three are on other records. 771 of the 941 were written without a login.
- The posts have about 6,200 `<img>` tags with these unique addresses: 5,117 on Google (`*.ggpht.com`, `*.googleusercontent.com`) and 899 on the old site. Of the 899, 883 have a local file; most of the others are smilies and files of WordPress itself.
- A Google address has a size segment, for example `/s144-c/`; about 4,480 have `s144-c` or `s72-c`. With `/s1600/` there, Google gives the large version. In a sample of 60 links, 58 worked, with 273 KB on average. The other two gave 403 and 404.
- Ten posts have more than 100 images. The largest is post 699, with 203.
- Shortcodes in the posts: `caption` (204), `gallery` (41), `map` (29), `box` (21), `toggle` (12), `spoiler` (7), `gview` (2), `one_half`, `one_half_last`, `peg-gallery` (1 each). Other square brackets are text. There are 45 iframes, mostly YouTube.
- 43 posts have links with `viewtopic.php`. The old IDs of topics and posts give their targets.
- 136 posts have more than one category. There are 23 categories and 175 tags.
- 10 posts have an empty body and a video in the meta field `siiimple_video`. 456 posts have a cover in `_thumbnail_id`.
- A comparison of the texts with the first posts of the forum topics, by sequences of five words, found 56 posts with 70% or more in common. 8 of these topics are in the closed forum 19. 34 posts have 20% to 70% in common, and these are different texts. 23 posts have only the same title, and some of these pairs are false.
- The Content-Security-Policy blocks inline styles and everything from other servers.
- The production image has no shell and no MySQL.

## Rules

### Raw copy

- The command `wordpress-copy` runs only on the computer of the developer. It makes the PostgreSQL schema `wordpress` from MySQL. The site works without this schema.
- MySQL runs in a separate container for this dump, not in the container of the phpBB copy (my choice). The README has the commands that make it and load the dump.
- Copy: published posts and pages, attachments, approved comments, categories, tags, the necessary meta fields and the users. Pages are in the copy only for later use.
- Never copy passwords, activation keys, sessions, IP addresses, spam, drafts or revisions. Copy the emails. No page, log, report or file in the repository shows them.
- A second run replaces the tables, but never loses the images that are already downloaded or their list.

### Images and files

- Collect the addresses from the texts, the galleries and the covers. For Google, download the version up to 1600 pixels. For the old site, take the original from the uploads directory, not the smaller copy that WordPress made (`name-300x200.jpg`).
- If an image is a link to a larger version of the same photo, take the larger version.
- Also take the PDF, DOC, KML, KMZ and GPX files of the old site that the posts link to.
- The files are in their own directory, outside Git. The name is the hash of the content. A table in the schema connects each old address with its file.
- Download slowly, so that Google does not block the address of the user: at most 2 requests at a time and at most 2 each second for all Google hosts together (my choice). The full download then takes about 45 minutes or more. After a network error, 429 or 5xx, wait longer before each new try. If 429 or 403 comes for 10 different images in sequence, stop the download with a clear message and keep what is saved. A second run gets only what is missing.
- Do not save an answer that is not an image. Its address goes into the report.
- The import puts the files into `MEDIA_DIR/articles`, in these sizes:

| File | Size | Use |
|---|---|---|
| Thumbnail | 320 pixels on the short side | Tiles in an article, covers in the list |
| Medium | 1024 pixels on the long side | Only for a single image in the text |
| Original | As downloaded | Opens with a click, as a usual link |

- Smaller files are JPEG. GIF files and PNG files with transparency keep their format. Never make an image larger. CSS does the crop, not the file.
- The site gives these files a long cache. Documents always download and never open in the browser, because a file must not run code on this domain.
- The address of a file does not check the access to the channel. The name cannot be guessed, and the posts were public.

### Mapping

- `internal/wordpress/articles.tsv` is in the binary. It has one row for each of the 460 posts: ID, date, title, channel, kind, forum topics.
- The channel is the ID of an old forum, so the phpBB import must run first. The kind is `article`, `discussion` or `skip`. The forum topics are IDs, and there can be none or more than one.
- A second file in the same directory connects the 19 authors with users of the old forum. It has no emails.
- Never write the title of a topic from a closed forum into the repository. An ID is permitted.
- Draft for the channels. A category with a subject wins over a general one:

| Categories | Channel (old forum) |
|---|---|
| Соревнования | Соревнования (18) |
| Южный Урал; Крым, Кавказ; Средняя Азия; Алтай, Сибирь; Дальнее зарубежье; Путешествия | Велопоходы (11) |
| Как выбирать | Велосипеды (17) |
| Ремонт | Железо (13) |
| Турклубная жизнь, События, Мероприятия, Люди | Турклуб «Спутник» (26) |
| Велодорожки в Уфе, Велогород, Безопасность на дороге, IBikeUfa | Новости веломира (7) |
| Новости, Видео, Авторские статьи, mainstream | By content: read the post |

- Short videos and announcements are discussions. Trip reports, results with a story, guides and essays are articles.
- Put a forum topic into the draft if it has 70% or more of the text in common with the post. For the posts with only the same title, read both and add the topic only if it is about the same event or subject.
- Authors with the same email on both sites: `admin` → 4 (Uralla), `Avanturist` → 3, `Irek` → 1528, `edges7` → 1905, `Zima` → 1926, `MFD` → 821. Authors with only the same nickname: `Timmy` → 9, `VKontakteUser22` → 14, `Sleepy` → 2522. The user must confirm these three.
- The other 10 authors become users without a password, with their display name as the nickname: «zemych», not the `loginza…` login.

### Import

- The command `wordpress-import` needs only PostgreSQL and the image directory, no internet. It is in the production image. The site can run at the same time.
- One import is one transaction. Two imports cannot run together. A trial does all the work of the database and prints the report, but saves nothing and writes no files.
- Files are written before the end of the transaction. After a failure, the next import uses them again.
- The import stops with a clear message, and changes nothing, if there is no owner, if there was no phpBB import, if a post is not in the mapping, if a channel or a forum topic from the mapping does not exist, or if the nickname of a new author is taken. It never connects an author to an account by nickname alone.
- Topics, posts and users get new IDs and keep their WordPress ID in a separate field. The IDs of posts and comments in WordPress are two different number spaces.
- The article is the first post of its topic. Its date is the date of publication. The comments follow in the order of time. Answers to comments are flat, as on this site.
- A comment has a user as its author only if a WordPress account wrote it and that account is one of the 19 authors or has the same email as exactly one imported forum user. All other comments have the name of a guest. The email of a comment without a login proves nothing.
- Forum topics never change. A separate table connects an article with its forum topics.
- A later import finds the records by the WordPress ID. It updates the title, text, author, date and connected topics. It never changes the channel, the kind, the pinned mark or the closed mark, because admins will change them on this site.
- Nobody can edit an imported text, because it has no Markdown source.
- The phpBB import must still work before and after this import.
- The report shows the numbers of new, updated and skipped records, images that are missing, internal links without a target, unknown shortcodes, articles without a cover, and comments that are not on a published post. Each problem has the WordPress ID.

### Text

- The HTML has only tags, classes and attributes that the converter writes itself. Links go only to `http`, `https` and `mailto`.
- Keep paragraphs, headings, lists, tables, quotes, code and emphasis. WordPress makes paragraphs from empty lines, so the converter must do this too. Headings of the text are below the page heading: `h1` becomes `h2`.
- Remove styles, scripts and unknown tags. The text of an unknown tag or shortcode stays; the text of a script or style does not.
- `[caption]` is an image with its caption. `[gallery]` and a group of small linked images are tiles. `[toggle]` and `[spoiler]` are blocks that open without JavaScript, as on the forum. `[box]` and the columns are usual text. `[map]` and `[gview]` are links to the map or the file.
- YouTube, Vimeo, maps and all other embedded pages are links to the source page. A video from `siiimple_video` is at the start of the text.
- All images load late (`loading="lazy"`) and have a reserved place, so the page does not move. Tiles are about 160 CSS pixels.
- An image without a file is a link to its old address with the text «Изображение» and the name of the server, as on the forum.
- Links to other posts of the old site and to the forum become addresses of this site. If the text of the link is its address, the text changes too. A link without a target stays as it was and goes into the report.

### Pages

- `GET /articles/` shows the articles from all channels that the person can see, 25 on a page, by date of publication, new ones first. Loading, page numbers and incorrect page numbers work as in the topic list of a channel.
- A row has the cover, title, start of the text, author, date, channel and number of comments. The cover is the thumbnail with a width of about 160 CSS pixels. Without a cover, the row has only text, with no empty box.
- An empty list shows «Статей пока нет.» (my choice). The side menu has the link «Статьи» after «Все каналы» (my choice).
- An article opens at the usual address `/topics/…/`. Below its text is the block «Обсуждения на форуме» with links to the connected topics. A connected forum topic shows «Статья: » and a link to the article below its first post (my choice).
- These links show only to a person who can see the target. For all others there is no sign that it exists.
- The topic list of a channel marks an article with «Статья».
- The topic list of a channel is in the order of the date of the latest post, not of its ID. Thus an imported article from 2007 is not above recent discussions. Pinned topics stay first. If two dates are equal, the larger ID is first.

### Out of scope

Redirects from the addresses of veloufa.ru, because the domain changed. Filters «Все / Обсуждения / Статьи» in a channel. Tags. A change of a discussion into an article. The 19 pages of the old site. A photo viewer with «next». Video players in the page. Writing and editing.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done. The tests must not need MySQL, the internet or the real copy, and they use invented data.

For checks with the real data, use a separate database. Do not run a real import into the database of the developer.

## Tasks

### Task 1: Copy and images

This task adds `wordpress-copy` and saves the photos while Google still has them. The rules "Raw copy" and "Images and files" apply, without the smaller sizes. The README explains the command.

- [x] the copy has 460 posts, 19 pages, 1,564 attachments and 941 comments, and Russian text is the same as in the source
- [x] the copy has the emails, and no password, activation key, session or IP address
- [x] the images and files are downloaded, and the report lists each address without a file
- [x] a second run downloads nothing that exists, and a stopped run continues

### Task 2: Draft of the mapping

This task makes the two mapping files from the copy. The rules "Mapping" apply. The user reviews them later, so the next tasks do not wait for it.

- [x] each of the 460 posts has a row with an existing channel and a kind, and posts from the general categories were read, not guessed from the category
- [x] each of the 19 authors has a row, and the three authors with only the same nickname are marked for the review
- [x] a test finds a missing column, an unknown kind and a repeated ID in the files

### Task 3: Conversion of the text

This task adds the converter from a WordPress post to HTML and the styles for its result. The rules "Text" apply. The converter gets the files and the targets of the links from its caller.

- [x] each shortcode, embedded page and type of link in the rules has a test, broken and nested tags included
- [x] scripts, `javascript:` links, event attributes and quotes in attributes cannot add a tag or an attribute
- [x] the converter handles all 460 real posts without a failure, no known shortcode stays in the result, and only the ten posts with a video field had an empty body

### Task 4: Import

This task adds the tables, the smaller images, the addresses of the files and `wordpress-import`. The rules "Import" and the sizes from "Images and files" apply. The README explains the trial, the import and the use on production.

- [x] an import of the real copy into a separate database, after a phpBB import, has numbers that agree with the source: the 460 posts without the skipped ones, and their comments
- [x] a second import adds nothing, keeps all IDs and keeps a changed channel, kind, pinned mark and closed mark
- [x] each reason to stop has a test, and the database is the same after it
- [x] a trial changes neither the database nor the directory of files
- [x] a document downloads, and an incorrect file name gives 404

### Task 5: Articles on the site

This task adds the page «Статьи», the marks, the links between articles and topics, and the new order in the channels. The rules "Pages" apply.

- [x] a guest, a member, a group member and an admin see only the articles and the connected topics of channels that they can see
- [x] an old article is not above a recent discussion in its channel, and the order of the forum topics is the same as before
- [x] on the real data, each page of `/articles/` and of the largest channel opens in less than 200 ms
- [x] the list, an article with 203 images and an article with a table are checked in a browser at widths of 375, 800 and 1440 pixels, without horizontal scroll of the page

## Post-Completion

- Make a second copy of the image directory after Task 1. Later, Google can remove the photos.
- Review `articles.tsv`: the channels, the kinds and the forum topics. Look first at the posts from «Новости», «Видео» and «Авторские статьи». Confirm that `Timmy`, `VKontakteUser22` and `Sleepy` are the same people on the forum.
- Run the trial import on the local site, read the report, then run the real one. Read some long reports with galleries, maps and tables.
- For production: make a backup, move the schema `wordpress` and the image directory, run the trial, then the real import. The phpBB import must be done there first. The server needs about 2 GB for the images, which is a rough estimate, and space for their backup.
- The schema `wordpress` and its dumps have emails. Keep them private, and delete the dump after the move.
