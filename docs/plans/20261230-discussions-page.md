# Discussions page

## Overview

The site shows forum topics only inside their channels. A visitor cannot see the recent conversations of the whole club in one place. The demo has this page: open `/demo/#forum`. This work adds the page `/topics/` with the discussions and articles from all channels that the person can see.

To sort these topics quickly, each topic keeps the ID and the date of its last post in the database.

The work is done when a person opens «Обсуждения» from the menu, sees the topics with the newest last post first, selects «Без ответов», goes through the pages, and opens a topic or its channel. All of this must work without JavaScript.

## Context

- The topic list of a channel is in `internal/channels`. It already has the topic row, the page numbers and the queries that check access. The menu is in `internal/ui`.
- The demo page is made by `renderTopics` and `topicCells` in `static/demo/home.js`, with styles in `static/demo/home.css`.
- Now each request finds the last post of every topic. For the topics of all channels this takes about 100 ms on the local database, which has 117,346 posts. The counts for both tabs take 12 ms.
- The local database has the imported data. A guest can see 7,207 topics: 6,924 discussions and 283 articles. 1,385 of them have no replies: 1,291 discussions and 94 articles. 26 topics are pinned, and the newest last post in the pinned ones is from 2016.
- Two imports write posts with SQL: `internal/phpbb` with a few statements for all posts, and `internal/wordpress` with one or two statements for each post. Both can change the date of a post that exists.
- An imported article has new IDs and old dates. So the post with the highest ID and the post with the newest date can be different.
- The project has no triggers yet. PostgreSQL does not permit a list of columns in a trigger that uses transition tables.
- `docs/todo/` is not in Git and is not part of this work. Do not commit it.

## Rules

### Last post

- `topics.last_post_id` is the ID of the post with the highest ID in the topic. `topics.last_post_at` is the date of that same post, not the newest date in the topic.
- The migration that adds the fields also fills them for all topics.
- Triggers on `posts` keep the fields correct after an insert, a change and a delete. A move of a post to a different topic updates both topics (my choice).
- The triggers run once for each SQL statement, not for each row. They calculate only the topics that the statement touched.
- The Go code of the two imports does not change.
- The fields are NULL only while a topic has no posts. Topic lists and their counts do not include such a topic.
- One index on the date and the ID of the last post serves the new page. It has discussions and articles.
- There is no field for the number of replies.
- The topic list of a channel also reads the new fields. Its look, order and contents stay the same: pinned topics first, then the newest last post. If two dates are equal, the higher post ID is first.

### Addresses

- `/topics/` shows all topics, both discussions and articles. `/topics/?filter=unanswered` shows the topics that have only one post. Both work with `?page=2`.
- An empty `filter` is the same as no filter.
- An unknown `filter`, a bad page number, a page after the last one and a damaged query (my choice) give 404.
- With no topics, the answer is 200 with the text «Тем пока нет.» or «Тем без ответов нет.». The tabs stay on the page.
- A database error gives the usual page with status 500.

### Contents and access

- The page shows discussions and articles together, the same as the page of a channel. An article has the mark «Статья», as there. A new comment moves an article up, the same as a discussion.
- Articles are in both tabs and in both counts. An article without comments is in «Без ответов».
- The list and both counts use only the channels that the person can see. A hidden or closed channel must leave no sign.
- A channel that the person removed from the menu still shows here. The menu is not an access rule.
- The order is the newest last post first, with the higher post ID first for equal dates. Pinned topics have no special place and no pin mark on this page.
- A page has 25 topics, the same as in a channel.

### Appearance

- The menu link «Обсуждения» is between «Главная» and «Статьи», with the icon `chat` from the demo. It is marked only on this page. The page of a topic still marks its channel.
- The title is «Обсуждения». The title of the browser tab is «Обсуждения — Турклуб «Спутник»» (my choice).
- Below the title are the tabs «Все темы» and «Без ответов», each with its count, in the style of the tabs on `/channels/`. Each tab opens page 1.
- Below the tabs is the line with the page numbers, only if there is more than one page. It works as in a channel: it stays in view, and after the title goes out of view it shows the name of the open tab and the count of its topics.
- The next page loads at the end of the list with `static/js/pages.js`. Without JavaScript, the link «Дальше» opens it.
- A topic row is the row of the channel page, plus the channel after the author: «Автор › # Снаряга · 2009». The channel has its colored mark and is a link to its page. A click on any other part of the row opens the topic.
- The lock of a closed topic stays. The year shows by the same rule as in a channel.
- The row on the channel page does not show the channel.
- Use the tokens of the site, not the values of the demo. The page never scrolls to the side.

### Out of scope

- Search, unread topics, bookmarks and «Новая тема».
- Changes to the demo and to the page «Статьи».

## Validation Commands

- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Topics keep their last post
The database has the new fields and keeps them correct by itself, and the channel page uses them. See "Last post".
- [x] The migration fills the fields for topics that exist, also when the post with the highest ID does not have the newest date
- [x] The fields are correct after an insert of many posts in one statement, a date change, a move to a different topic, and a delete of the last post and of all posts
- [x] After each of the two imports, and after a second run of each, every topic has the correct fields
- [x] The channel page gives the same topics in the same order as before

### Task 2: The page «Обсуждения» works
The page, its tabs and the menu link are ready. See "Addresses", "Contents and access" and "Appearance".
- [ ] A guest, a member, a person in the group of a channel and an admin each see the correct discussions, articles and counts
- [ ] Both tabs work alone and with page numbers, and bad addresses and empty results give the answers from the rules
- [ ] In a row, the channel link opens the channel and the rest of the row opens the topic. Pinned topics are in date order
- [ ] On the local database, the query for the first page of «Все темы» uses the new index and does not read all posts
- [ ] The page is correct at 375, 800 and 1440 px, with and without JavaScript

## Post-Completion

- Look at the page in Safari and on a real phone.
- The migration runs when the new version starts on the server. Make a backup of the database first.
