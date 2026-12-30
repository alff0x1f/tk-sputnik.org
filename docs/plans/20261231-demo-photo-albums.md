# Demo photo albums

## Overview

The section «Фотоархив» of the demo (`/demo/#photo`) is too simple: six albums with three small photos each, which open
in a small dialog. We replace it with albums of real club trips. Each album has its own page with a photo grid and a
full-screen view. Club members use the demo to judge how the future site can look.

The work is done when the list, the album pages and the full-screen view obey the rules below, and the user approved the
selected photos.

## Context

- The video section (`static/demo/video.js`, `video.css`) is the model: each video has its own address, "Back" restores
  the list, and there are likes, comments and a share button. Addresses are handled in `select` and `restoreSection` in
  `static/demo/home.js`. `restoreSection` closes an open dialog on each `popstate`.
- `static/demo/media.js` has the current albums. `video.js` also uses its function `mediaUrl`.
- The photos come from articles of the old club site. They are in the local database (`make db`, port 5433) and in
  `media/articles/`, which git ignores. The first post of an article is the row in `posts` with the same `wordpress_id`
  as the topic. Its HTML refers to `/article-files/<sha256>.jpeg`, `<sha256>-320.jpeg` and `<sha256>-1024.jpeg`. The file
  without a suffix is the original.
- The user `Uralla` published most of these articles, but frequently did not write them. The text shows the real author.
- The publication date is not the trip date. The ski trip was in December 2011, as its article says. The publication
  date in the database, January 2011, is an error: the articles with the next numbers and the first comments are from
  January 2012.
- The Iremel article gives no dates. The album takes them from the camera data of the photos.

## Rules

### Albums and photos

| Article | Topic id | `wordpress_id` | Photos | Usual long side | Filter |
| --- | --- | --- | --- | --- | --- |
| Памирский Тракт | 8981 | 527 | 83 | 1600 px | Велопоходы |
| ВелоУфимская пятерка в Крымской тройке | 8977 | 516 | 98 | 1600 px | Велопоходы |
| Новогодняя Абхазия. Абаалдеть... | 8887 | 1202 | 107 | 1024 px | Велопоходы |
| На Иремель - наш велоолимп | 9099 | 3233 | 56 | 1200 px | Велопоходы |
| Лыжный ПВД на Воробьиные горы | 8958 | 2356 | 49 | 1600 px | Зима |
| Снежинка 2011 - Отчет | 8965 | 685 | 88 | 800 px | Зима |

- Each album has 12-20 selected photos. Prefer sharp photos, and mix landscapes, people and camp life. Do not take
  maps, charts or photos that show a person in an embarrassing situation.
- The six new albums replace the current six. Keep the old image files: other sections use them.
- Each photo has two JPEG files: about 480 px for the grid and at most 1600 px on the long side for the full-screen view.
  Never enlarge a smaller original.
- All new files together are at most 30 MB, because they are embedded in the binary.
- Remove the metadata from the files, but keep the correct rotation (my choice: it can contain coordinates).
- Take titles, trip dates, places, authors, participants, captions and days from the article. Do not invent them. If the
  article does not give a fact, leave it out. If it does not name the author, show the user who published it.
- Write participants as the article does, but without patronymics and years of birth (my choice).
- **Before the first commit with photos, show the user all selected photos on one local page, grouped by album, and wait
  for approval.** People are recognizable in them. Do not publish this page on the internet.

### List

- Three cards in a row on a computer, two on a tablet, one on a phone.
- A card has one large cover with two small photos beside it. Below: title, place and dates, author, photo count.
- Filters: «Все», «Велопоходы», «Зима». Search covers title, place, author and year, and treats «ё» as «е».
- The newest trip is first. `album-1` is the newest, `album-6` the oldest (my choice).

### Album page

- The address is `/demo/#album-N`. "Back" returns to the list with the same filter, search and scroll position.
- An unknown album, such as `#album-99`, opens the album list.
- «Фотоархив» stays the current item in the menu.
- From top to bottom: the link «Все альбомы»; the title; a line with place, dates and photo count; the author with an
  avatar; the participants as names; a description of 2-4 sentences, shortened from the article; the buttons
  «Нравится», «Поделиться», «Читать отчёт»; the grid; the comments. There is no large cover.
- «Читать отчёт» opens a dialog with the start of the article and the note «В демо доступно только начало статьи.», as in
  `/demo/articles/`. Do not link to the real article: its number differs between servers.
- The grid keeps the proportions of the photos and fills each row to the full width, without visible cropping. The last
  row does not stretch its photos (my choice). Row height is about 220 px on a computer and 140 px on a phone.
- Only CSS makes the layout. The data has the width and height of each photo, so the page does not move during loading.
  Photos load when the user scrolls to them.
- Day headings, such as «День 3. Перевал», appear only in albums where the article gives the days.
- Comments work as in the video section: a list, and a form that needs the demo login. New likes and comments disappear
  after a reload.
- Sample likes and comments are invented. Put them only under the fictional names that the demo already uses, never
  under the name of a real author or participant.

### Full-screen view

- A click on a photo opens a standard `<dialog>` on a dark background over the album page. The address is
  `/demo/#album-1/7`, where 7 is the number of the photo from 1. A direct link to this address works.
- "Back", Esc and the close button close the view. The album page stays at the same place. After a direct link, Esc and
  the close button show the album and do not leave the site.
- Moving between photos replaces the address, so one "Back" closes the view.
- An unknown photo number, such as `#album-1/99`, opens the album page (my choice).
- The photo fits the screen but is never larger than its real size.
- At the top: «7 из 18», a button that copies the link, a close button. At the bottom: the caption, if there is one.
  There is no strip of small photos.
- Controls: arrows on the left and right, the left and right keys, Esc, and a swipe on a phone. A pinch zoom is not a
  swipe. At the first and last photo the view stops, and the arrow is disabled.
- The focus stays inside the view. After closing, it goes to the photo in the grid that was shown last.
- The small photo shows first and the large one replaces it. The next and previous large photos load in advance. If a
  large photo does not load, the small one stays.

### Code

- The section has its own `static/demo/photo.js` and `static/demo/photo.css`. `media.js` keeps only `mediaUrl`.
- No Go code changes. Pages load nothing from other servers, and the security policy of the site stays the same.

### Out of scope

Upload of photos, creation of albums, «Кто на фото?», a photo section on the real site, links to real articles.

## Validation Commands

- `make generate format lint test`

The project has no JavaScript tests. Check the behaviour of each task in Chrome at widths of 390, 820 and 1440 px, with
no errors in the console. All commands pass before a task is done.

## Tasks

### Task 1: Selected photos and album data

The image files and the data of the six albums are ready, and the user approved them. See "Albums and photos".

- [x] Six albums have 12-20 photos each, in two sizes, within 30 MB and without metadata
- [x] The data has the facts from the articles, the width and height of each photo, and captions and days where the
      article gives them
- [x] The user saw all selected photos on one page and approved them before the commit

### Task 2: Album list and album pages

The new list replaces the old one, and each album opens at its own address. See "List", "Album page" and "Code".

- [x] The list shows six albums, and the filters and the search work together
- [x] An album opens from a card and from a direct link, and "Back" restores the filter, search and scroll position
- [x] The grid fills the rows at all three widths, and the page does not move while photos load
- [x] Likes, sharing, the report dialog and comments work, and an unknown album opens the list
- [x] The video section and the feed on the demo home page work as before

### Task 3: Full-screen view

A photo opens over the album page at its own address. See "Full-screen view".

- [ ] A photo opens from the grid and from a direct link, and closes with "Back", Esc and the button as the rules say
- [ ] Arrows, keys and swipe move between photos, stop at both ends, and add nothing to the browser history
- [ ] The focus returns to the photo that was shown last
- [ ] A small original is not enlarged, and a failed large photo leaves the small one on the screen

## Post-Completion

- Check the swipe on a real phone, and the page in Safari and Firefox.
- Ask the club if the people in the photos agree to their use in the demo.
