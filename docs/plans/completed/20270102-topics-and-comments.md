# New topics and comments on the site

## Overview

The pages `/channels/…/` and `/topics/…/` can only be read now. Members must be able to start topics, write comments and reply to comments, as in the demo. The demo topic editor is `/demo/#new-topic`. The demo comments are on `/demo/forum/t/1294/`.

The work is done when a member writes a topic with formatted text and photos, other members comment and reply below a comment, and each member sees which messages are new on all their devices.

## Context

- The demo is the reference for appearance and behavior. Its code is in `static/demo` (`editor.js`, `comments.js`, `compose.js` and their CSS). Its rules are in `docs/plans/completed/20270101-demo-comments.md`. Where this plan is different, this plan is correct.
- The demo keeps all data in the browser. Its scripts are global and depend on `home.js`.
- `posts.source` was made for Markdown. A check in the database permits exactly one origin for each post: `source` or an ID from an old site. Imported posts have no source.
- The order of posts is the ID. New posts always get IDs above those of the old forum. A trigger on `posts` keeps `topics.last_post_id` up to date.
- An import can change the ID of a user. Each reference to `users` must follow it with `ON UPDATE CASCADE`.
- `cmd/sputnik` sets `ReadTimeout` to 10 seconds for the full request. A phone cannot send many photos in this time.
- The Content-Security-Policy blocks inline scripts and `style` attributes in HTML. It permits `blob:` images.
- Squire has no Markdown support. Squire and DOMPurify are in `static/vendor`. The old smileys of the real site are in `static/img/smilies`.
- `internal/media` keeps files under the hash of their content and makes previews. It reads JPEG, PNG and GIF, but not WebP.
- After a login, the page loads again.

## Rules

### Access

- Each logged-in member who can see a channel can write topics and comments in it. The server checks this again for each request. If the person cannot see the channel or topic, the answer is 404.
- A closed topic has no comment field and no «Ответить» buttons. The server rejects comments to it, also when the topic closed while the person was writing.
- A guest sees the comment field, «Ответить» and «Новая тема». A click opens the login dialog. After the login, the field or page that the person wanted opens.

### Comments and replies

- There are exactly two levels. `posts.parent_id` is the first-level comment above a reply. `posts.reply_to_id` is the reply that this reply answers. It is empty if the answer is to the first-level comment.
- The database makes sure that both columns point to posts of the same topic. The server rejects a third level, the topic text as a parent, and a `reply_to_id` from a different group.
- Old imported comments stay flat on the first level. People can reply to them.
- A page has 20 first-level comments with all their replies, in the order of ID. A group never splits between pages. Nothing is folded.
- The count of comments includes replies. «Без ответов» has only topics without comments and replies.
- `/posts/<id>/` of a reply opens the page of its group, at the reply.
- A reply moves its topic up in the lists, the same as a comment.
- The bottom field, the fields in the groups, the keys, the name at the start of a reply to a reply, and the smiley panel work as in the demo.
- A new reply appears at the end of its group and the page does not move. After a new comment, the person goes to it on the last page.
- The source of a comment is Markdown too: bold, italic, strikethrough, lists, quotes and links, with the rules of a topic. There are no subheadings, and an image in the text becomes a link. The field is a normal text field without a toolbar and a preview. An old smiley is its name between colons, for example `:smile:`.

### Topic editor

- The editor is the page `/topics/new`. The button «Новая тема» is in each channel and in «Обсуждения». From a channel, that channel is already selected. The list has only the channels that the person can see.
- The editor is visual, based on Squire. It has bold, italic, strikethrough, subheading, lists, quote, link, photo, smiley, undo and redo. There is no underline: Markdown does not have it.
- The button «Markdown» changes between the visual text and the source. The person can edit and publish in both modes.
- The source of a topic is Markdown. The server receives Markdown only and makes the HTML. It never accepts HTML from the browser.
- Our own script in the browser changes the visual text into Markdown, locally. Only the server changes Markdown into HTML, with `goldmark`, for the topic page and for the return from the source mode. Thus both show the same result.
- If the return from the source mode fails, the editor stays in the source mode with all text and shows a message.
- Text must survive the change to Markdown and back. Characters that have a meaning in Markdown stay normal text. Pay attention to bold inside a word or next to punctuation, nested lists and line breaks.
- HTML inside Markdown shows as normal text. Links can be `http`, `https` and `mailto` only. An image from another server becomes a link.
- After publication, the new topic opens. «Назад» must not open an empty editor.

### Photos

- The browser makes photos smaller, to 1600 px on the long side, and saves them as JPEG. This also removes the place where the photo was taken. A transparent image gets a white background (my choice).
- Photos go to the server together with the text in one request. There is no separate upload, so the server never has files of unfinished drafts.
- In the Markdown that the browser sends, a photo is `![](photo:<id>)`. The server replaces it with the address of the saved file. A photo that the text does not use is not saved.
- The server accepts only complete JPEG files, at most 1600 px on the long side and 3 MB each (my choice). It makes a preview and keeps the files in the directory `posts`, through `internal/media`.
- One request is at most 50 MB (my choice). If the photos are larger together, the browser tells the person before it sends them.
- The time limit for reading the request must be longer for requests with photos only: 5 minutes (my choice). It stays 10 seconds for all others.
- In a comment, photos are below the text. A comment or topic can have only photos. Its text in the lists of topics is then «Фото» (my choice).

### Limits

| | Text | Photos |
| --- | ---: | ---: |
| Topic | 50,000 characters of Markdown | 50 |
| Comment | 5,000 characters | 10 |

- The title has 1 to 120 characters.
- The browser and the server both check the limits. They apply only to new messages, never to imported ones.

### Drafts and sending

- Drafts are only in the browser, in a database separate from the demo. There is one draft for a new topic, one for the bottom field of each topic and one for each group of replies.
- A draft belongs to an account. Another member on the same computer never sees it.
- A draft keeps the mode of the editor, visual or source, and opens without a request to the server.
- A draft goes away only after the server confirms the message. If the network or the server fails, the text and photos stay in the field with a message in Russian.
- Drafts and their photos without a change for 30 days are deleted (my choice).
- Each message has a key that stays the same when the person sends it again. The server makes no second copy for the same author and key. It answers as it did the first time.

### New messages

- When a member opens a topic for the first time, all its messages count as read. `topic_visits` keeps the last post at that moment. Writing a topic counts as opening it.
- After that, each later comment or reply is new until the member sees it. `post_reads` keeps the messages that the member saw. Own messages and imported messages are never new.
- A message is seen after at least half of it is on the screen for 2 seconds. For a message higher than the window, half of the window is sufficient. The browser sends seen messages in groups.
- New messages have the blue dot, the light background and the text «Новый» for screen readers. The button «3 новых» goes through them in the order of the topic, also on other pages, as in the demo.
- The marks are the same on all devices of the member. Guests have no marks.

### Code

- Topics, comments and marks are in `internal/channels`. The change of Markdown and comment text into safe HTML is in a new package `internal/markdown`. `goldmark` is the only new dependency.
- Copy the code of the demo into `static/js` and the normal CSS, and change it there. Do not share code with the demo. The demo does not change.

### Out of scope

Edit and delete of messages, notifications, likes, drafts on other devices, marks of new messages in the lists of topics, and import of photos into old posts.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behavior, and all these commands pass before the task is done. The project has no JavaScript tests and gets no npm. Check the scripts in a browser at 1300 px and 390 px width, with the keyboard only too, and with no errors in the console. Use a separate database for these checks, not the data of the developer.

## Tasks

### Task 1: Members write comments and replies

The topic page has the bottom field and groups of replies, with text, smileys and drafts. Photos come in Task 3.

- [x] a comment from the first page opens on the last page, and a reply appears in its group without a move of the page
- [x] pages, counts and `/posts/<id>/` are correct for topics with groups and for old topics without them
- [x] the server rejects guests, hidden channels, closed topics, wrong parents and text over the limit
- [x] the same message sent two times gives one comment, and a failed request loses no text
- [x] a draft comes back in its own field, and only for its own account

### Task 2: Members write topics in the visual editor

The page `/topics/new` makes topics with Markdown as the source. Photos come in Task 3.

- [x] a topic with each format of the toolbar looks the same in the editor and on its page
- [x] a set of difficult examples stays the same after the change to Markdown, through the server and back
- [x] dangerous links, HTML and images from other servers do nothing harmful in the result
- [x] a topic can be published from both modes, and its draft comes back in the mode in which it was left
- [x] text pasted from Word or a website keeps only the formats of the toolbar

### Task 3: Topics and comments have photos

- [x] a topic with 50 photos and a comment with 10 photos are published, also on a connection that needs more than 10 seconds
- [x] photos in drafts come back after a page load, also after a change to the source mode and back
- [x] a wrong file, one photo too many and a damaged request each give a message, and nothing is saved in part
- [x] the page shows previews, and a click opens the large photo

### Task 4: Members see new messages

This task also updates `AGENTS.md` and `README.md` with the facts that the code does not show.

- [x] the first visit to an old topic shows no marks, and later comments and replies of others are new
- [x] the button goes through the new messages on all pages and disappears after the last one
- [x] a message that was on the screen for 2 seconds is not new on another device, and a message below the screen is still new

## Post-Completion

- Check that the proxy in front of the site permits requests of about 50 MB and uploads of several minutes.
- Check that the directory `posts` is in the backup of the media volume.
- Try both fields on a real phone: the keyboard must not cover them.
- Plan edit and delete of messages as the next work.
