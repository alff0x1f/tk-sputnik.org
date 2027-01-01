# Two-level comments in the demo discussion

## Overview

The demo topic `/demo/forum/t/1294/` has 101 comments on 6 pages. Now a person writes a comment in a dialog, and each reply goes to the end of the last page with a quote. The only «Комментировать» button is at the top.

This work replaces the dialog with a writing field at the bottom of the window, similar to twist.com. It also adds replies below the comment that they answer, and marks for new replies. The demo is the place to try this behavior before the real site gets it.

The work is done when a person logs in to the demo, writes a comment from any page, replies to an old comment in its place, adds photos and smileys, and goes through the new replies with one button.

## Context

- The demo is static: six files `internal/demo/topic-*.html` with scripts and styles from `static/demo`. All comments of a person stay in the browser.
- `demoReplies` in `static/demo/home.js` comes from `sessionStorage`. The list of topics on `/demo/` uses it for the count and the last reply.
- `static/demo/editor.js` is the editor for new topics on `/demo/`. It already makes photos smaller (1600 px), keeps drafts in IndexedDB and has the list of 11 old smileys. The topic pages do not load it.
- `profile` in `home.js` is the demo login. Each page load resets it.
- The Content-Security-Policy is `default-src 'self'`, with `blob:` also permitted for images. It blocks inline scripts and `style` attributes in HTML.
- The static files are embedded into the binary. A change is visible only after a restart of the site.
- The working tree already has a finished change that is not committed: the demo comments have no numbers, and the date is the link, as on the real site. Commit it first and separately, as `feat(demo): make the date of a comment its link`.

## Rules

### Bottom field

- A line with the avatar and «Написать комментарий…» stays at the bottom of the discussion column, on desktop and phone. It replaces the «Комментировать» button and the dialog.
- A click expands it in place: the text field, then the photo button, the smiley button and «Отправить». It grows with the text up to 40% of the window height, then scrolls inside.
- Esc or a click outside closes it. If there is unsent text or a photo, the closed line shows the mark «Черновик» and the start of the text, or «Фото» if there is no text.
- If the smiley panel is open, the first Esc closes only the panel (my choice).
- Ctrl+Enter or ⌘+Enter sends. Enter makes a new line.
- A guest sees the same line. A click on it or on «Ответить» opens the login dialog. After the login, the field that the person wanted opens.
- The field must not cover the last comment or the links at the end of the page.

### Replies

- There are exactly two levels. Replies are below their first-level comment, in the order of time, with an indent and a thin vertical line. On a phone the indent is small.
- All replies are always visible. Nothing is folded.
- «Ответить» is on comments and on replies. It opens a field at the end of that group. While it is open, the bottom field is hidden. Only one field is open at a time.
- A reply to a reply stays on the second level. It starts with the name of that person, which is a link to the original reply. A reply to the first-level comment has no name at the start. The name is not part of the editable text. The open field shows it and has a button to remove it (my choice).
- The bottom field and each group have their own draft. Drafts stay after a page load.
- The old comments stay flat on the first level. Their quotes do not change.
- Replies do not count toward the 20 comments of a page. A group never splits between pages.

### After sending

- A reply appears at the end of its group, and the page does not move.
- A new comment goes to the end of page 6, and the person goes there too. Page 6 grows: the demo gets no page 7 (my choice).
- The order of the comments never changes.

### New replies

- The demo has 7 sample replies in groups on pages 1, 3 and 5, and 3 of them are new, one on each of these pages (my choice). One sample is a reply to a reply. Their authors are invented members from `static/demo/members.js`. A real author from the forum must never have a text that they did not write.
- A new reply has a blue dot and a light background. Screen readers get the text «Новый».
- The button «3 новых» is above the bottom field on the right, with the correct Russian form: «1 новый», «2 новых». It is not there if nothing is new.
- Each click goes to the next new reply in the order of the topic, also on another page. After the last one it continues from the first.
- A reply stops being new after at least half of it is on the screen for 2 seconds (my choice). The dot and background then go away, and the number decreases. This stays until the tab closes.
- The replies of the person are never new.

### Content

- A comment has text, photos and smileys. There are no headings, lists or other formats.
- The smiley panel has about 40 modern emoji first, as Unicode characters that the device draws, then the 11 old forum smileys. It has no search and no full catalog. A smiley goes to the position of the cursor.
- The limits are 5,000 characters and 10 photos (JPEG, PNG, WebP). A comment can have only photos. An empty comment cannot be sent.
- Text is always escaped. Only `http` and `https` addresses become links.
- Each photo in the field has a preview and a button to remove it.
- If a photo does not load, is over the limit or has a wrong type, or if the storage is full, a message in Russian appears in the field. The text and the other photos stay.

### Dates and counts

- Comments and replies have no numbers. The date is the link, in the same style as the other dates, and it opens the correct page at the correct place.
- The head «101 комментарий» and the list of participants count comments and replies together, with the samples. The count on `/demo/` is the same number.

### Storage

- Comments and the marks of read replies stay in `sessionStorage`, so they go away with the tab. Drafts and photos are in IndexedDB.
- Photos that belong to no comment and no draft are deleted after one day. A photo of a comment in an open tab is never deleted.
- Comments in the old format in `sessionStorage` are ignored without an error (my choice).
- The demo login stays until the tab closes, on all demo pages. Correct each text that says that the profile or a comment goes away after a reload, if this is no longer true.

### Code

- The comments are in a new file `static/demo/comments.js`. One field component serves the bottom line and the replies.
- Photo resize, draft storage and the list of old smileys move from `editor.js` to one shared file for both editors. The topic editor must work as before, and a draft of a topic that a person already has must stay.

### Out of scope

The real `/topics/…/` pages, the database, Go handlers, notifications, edit and delete of comments, likes, a full emoji catalog, and folding of groups.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behavior, and all these commands pass before the task is done. The project has no JavaScript tests and gets no npm. The Go tests check that the pages and scripts open. Check the behavior in a browser at 1300 px and 390 px width, with the keyboard only too, and with no errors in the console.

## Tasks

### Task 1: The bottom field and groups of replies work with text

A person logs in once, writes comments in the bottom field and replies inside the groups. The sample replies are there, without the marks for new ones. The dialog is gone.

- [ ] the demo login stays after a change of page, and a guest who logs in gets the field that they wanted
- [ ] a comment from page 1 appears at the end of page 6, and a reply appears in its group without a move of the page
- [ ] a reply to a reply stays on the second level, and the name at its start opens the original reply
- [ ] each draft comes back after a page load in its own field
- [ ] the count in the topic, the participants and the topic list on `/demo/` agree

### Task 2: Comments have photos and smileys

The two editors share the code for photos, drafts and old smileys.

- [ ] a comment with text, photos, modern emoji and old smileys looks correct after a page load
- [ ] a wrong file, an 11th photo and a full storage each give a message, and the text stays
- [ ] photos in drafts come back after a page load, and only old photos without an owner are deleted
- [ ] the topic editor on `/demo/` publishes a topic with a photo and a smiley, and its draft comes back

### Task 3: New replies have marks and a button

- [ ] the button goes through the 3 new replies on pages 1, 3 and 5, and then disappears
- [ ] a reply that was on the screen for 2 seconds is not new after a page load, and a reply below the screen is still new
- [ ] the button and the field do not cover each other or the text at 390 px width

## Post-Completion

- Try the field on a real phone: the keyboard of the phone must not cover it.
- Decide whether the two levels are good enough for the real `/topics/…/` pages.
