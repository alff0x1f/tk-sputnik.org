# Demo photo album editor

## Overview

The section «Фотоархив» of the demo (`/demo/#photo`) shows ready albums of club trips. We add an editor, so a club member
can make such an album in the browser. The author selects many photos at once, and the editor puts them into sections by
day: «День 1» with its photos, «День 2» with its photos. Each section can also have text. Thus one publication is an
album without text, or a report by day with text.

Club members use the demo to judge how the future site can work. The work is done when a person can make, arrange and
publish an album of 100 photos on a computer and on a narrow screen, and the rules below are true.

## Context

- Work on the branch `feat/demo-photo-albums`. Its draft pull request #62 is only a reference: do not push and do not
  merge.
- The demo is plain HTML, CSS and scripts in `static/demo` and `internal/demo/home.html`. It has no server part.
- `static/demo/photo.js` has the album data, the album page and the full-screen view. Photos are files there, and each
  album has a report and exactly three cover photos.
- `static/demo/editor.js` is the editor of topics. It already makes photos smaller and keeps a draft with photos in
  IndexedDB (`club-demo`, store `drafts`, key `topic`). A published topic stays in memory until a reload.
- The security policy permits `blob:` images and blocks style attributes in HTML. Custom properties set from a script
  work.
- The binary embeds the assets, so restart the server to see a change.
- The photos in `static/demo/albums` have no metadata. To make test photos with a date, use `exiftool`
  (in `/opt/homebrew/bin`).
- The project has no JavaScript tests and no npm, by decision. Keep browser test scripts outside the repository.
  Scripts from the album work, with `playwright-core`, can still be in
  `/private/tmp/claude-501/s/987407543718/scratchpad/pw`: `serve.js` is a static server with the same security policy,
  `lib.js` has helpers, and `t2.js`, `t3.js` and `t4.js` check the album pages.

## Rules

### General

- The editor looks like the other club pages: feed, discussions, tasks and the editor of topics. Do not take the look of
  the video section, because it imitates YouTube on purpose.
- No changes in Go code, the database or the security policy. No new libraries.
- The editor of topics works as before.
- All actions work with touch and with the keyboard. Drag and drop is only an addition for a mouse.

### Page

- «Фотоархив» has the button «Новый альбом» at the top right. It opens `#new-album`. Browser "Back" returns to the list.
- A person can use the editor without login. Only «Опубликовать» asks for login. A cancelled login changes nothing in the
  editor, and a login does not rebuild it.
- Fields of the album: title (required), place, kind («Велопоходы» or «Зима», the first is the default), participants,
  description, dates.
- The dates come from the photos, in the format of the other albums. After the author changes them, the editor does not
  change them again. If there are no dates, the published album does not show them.
- Limits (my choice): title 120 characters, caption 200, text of a section 5,000.

### Adding photos

- A large area says «Выберите фото или перетащите их сюда». It accepts many files at once: JPEG, PNG and WebP. The file
  dialog must list only these types, because then an iPhone converts HEIC to JPEG.
- The editor processes the photos one at a time and shows the progress, for example «34 из 100». The page stays usable.
  Publishing is not possible before the end.
- Read the date from `DateTimeOriginal` of the original JPEG, with a small parser of our own. Use the camera time as it
  is, without time zones. PNG, WebP and a JPEG without this date have no date. A damaged date block is the same as no date.
- Keep two JPEG copies of each photo: at most 1600 px and at most 480 px on the long side. Never enlarge. Keep the correct
  rotation. The copies have no metadata, because it can contain coordinates. The grid uses only the small copy.
- An album has at most 200 photos. Extra files are not added.
- A file that does not open or has another format does not stop the others. After the end, the page lists the names of all
  files that were not added, with the reason.

### Sections by day

- A section has a title, an optional plain text field that grows with the text, and a photo grid.
- Photos from the large area go to the section with the same date, after the photos that are already there. If there is no
  such section, a new one appears before the first section with a later date. New photos of one section are in order of
  time. Photos that are already in the album never move.
- Photos without a date go to the section «Без даты» at the end.
- The button «+ Фото» in a section adds photos to the end of that section. Their dates do not matter for the place.
- The title of a day section is «День N». N counts calendar days from the earliest section date, so a day without photos
  leaves a gap: «День 1», «День 3». When an earlier day appears, the numbers change. A title that the author changed
  never changes.
- «+ Раздел» adds an empty section without a date at the end (my choice).
- The section menu has «Выше», «Ниже» and «Удалить». The delete asks for confirmation if the section has photos or text.

### Work with photos

- A click marks a photo, and a second click removes the mark. Many photos can be marked, also in different sections.
- While photos are marked, a panel at the bottom shows their count and the actions. It must not cover the last photos.
- «В другой раздел» moves the marked photos to the end of the selected section and keeps their order.
- «Раньше» and «Позже» move the marked photos one place inside their sections.
- «Удалить» deletes the marked photos after a confirmation (my choice).
- «Начать новый раздел отсюда» is available only for one marked photo. This photo and all photos after it go to a new
  section directly below. The new section has no date and an empty title, so later photos of that day still go to the old
  section (my choice).
- For one marked photo, the panel also has a caption field and «На обложку».
- With a mouse, a photo can be dragged to another place or another section. If the photo is marked, all marked photos move
  with it (my choice).
- The cover has three photos. The first selected one is the large one. The first photos of the album fill the free places.
  When three are selected, the author must remove one before selecting another (my choice). A deleted photo leaves the
  cover.

### Draft

- There is one album draft in the browser, separate from the topic draft. It opens again with the editor and contains all
  fields, sections, photos, captions and the cover.
- Write each photo only once, as its own record. A later change saves only the text and the order. The draft of a long
  album is up to 100 MB, and writing it again after each change is too slow.
- A photo that is not in the draft any more leaves no record behind.
- If the browser refuses to save, the page shows «Черновик не сохранён». The editor and publishing continue to work.
- «Удалить черновик» asks for confirmation and empties the editor. Publishing also deletes the draft.
- Leaving the page during processing stops it. The photos that are ready stay in the draft.

### Publishing

- Publishing needs a login, a title and at least one photo. If the title or the photos are missing, the page says what is
  missing and moves the focus there.
- Sections without photos and text are left out. A section with an empty title has no heading.
- The album becomes the first in the list and has the address `#album-new-1`, then `#album-new-2`. It opens after
  publishing. "Back" from it does not open the old editor content.
- It uses the same page as `#album-1`, with the full-screen view, photo addresses, likes, comments, filters and search.
  The author is the member. The section text is between the heading and the photos. «Читать отчёт» is not there.
- The section text and the description keep their paragraphs. `http` and `https` links are clickable. All other text is
  escaped.
- An album with one or two photos has a correct cover in the list.
- The album stays until a reload. A note near «Опубликовать» says this. After a reload, its address opens the list.

### Out of scope

- Rotation, crop and text formatting.
- Changes to a published album. The real site will need them, but the demo does not.
- Work of several people on one album, and a merge of changes from two browser tabs.

## Validation Commands

- `make generate format lint test`

Also check each task in Chrome at 390, 820 and 1440 px, with no errors in the console. These checks and the command pass
before the task is done. The earlier album checks (list, album page, full-screen view) must still pass.

## Tasks

### Task 1: An album from photos can be published

The page `#new-album` with the album fields, adding of photos, sections by day with text, and publishing. The rules
"Page", "Adding photos", "Sections by day" and "Publishing" apply. The cover is the first three photos.

- [x] Photos of several days, with a day without photos and with photos without a date, go to the correct sections; a second portion of photos does not move the first one
- [x] 100 photos are added while the page stays usable; damaged files, wrong formats and files above 200 are listed by name, and the others are added
- [x] The copies have the correct rotation and size and no metadata
- [x] The published album works in the list, on its page and in the full-screen view, with and without section text, and also with one photo
- [x] Publishing works with a login before it, during it, and after a cancelled login; a topic with photos can be published as before

### Task 2: The author can arrange the photos

Marks, the panel with actions, drag and drop, captions and the cover. The rules "Work with photos" apply.

- [ ] Move to another section, order, new section, delete and caption work with a mouse, touch and the keyboard, and the published album shows the result
- [ ] Drag and drop moves one photo or all marked photos, inside a section and between sections
- [ ] The selected cover appears in the list, also after a cover photo is deleted
- [ ] With 200 photos, marks and moves have no visible delay

### Task 3: The draft survives a reload

The rules "Draft" apply.

- [ ] After a reload or a visit to another page, the editor has the same fields, sections, photos, captions and cover
- [ ] A change of text does not write the photos again, and no photo records stay after a delete, a publication or «Удалить черновик»
- [ ] When the browser refuses to save, the message appears and publishing still works
- [ ] The topic draft and the album draft do not change each other

## Post-Completion

- On a real iPhone and a real Android phone, select photos from the gallery. Check that the date of the photo survives. If
  it does not, the photos go to «Без даты», and the author must divide them by hand.
- Check the editor in Safari and Firefox.
- Show the editor to one or two club members who make trip reports, and watch where they stop.
