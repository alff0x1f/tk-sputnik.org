# Articles page

## Overview

The page `/articles/` shows the articles of all channels as a plain list. The demo `/demo/articles/` has a better design: a large article «Из архива», filters by topic and year, and a grid of cards. This work brings that design to the real page, with real data and access rules.

The work is done when a person opens `/articles/`, sees the article of the day and the cards, selects a topic and a year, and opens an article. All of this must work without JavaScript.

## Context

- The page is in `internal/channels/articles.go` and `articles.templ`. The demo is in `internal/demo/articles.html`, `static/demo/articles.css` and `static/demo/articles.js`.
- The local database has the imported data: 283 articles from 2007 to 2018. 170 have a cover and 113 do not. Channels: «Велопоходы» 132, «Соревнования» 55, «Турклуб "Спутник"» 52, and 10 other channels with 44 in total.
- `topics.cover` has the name of a file in `MEDIA_DIR/articles`. It is the `Thumbnail` size of the import: 320 px on the short side, or the original if that is smaller. This is not sharp enough for the large block.
- The import already calculates the `Medium` size (1024 px on the long side, or the original if that is smaller), but does not save it for covers. The originals are in `wordpress-files`. For 132 of the 170 covers, the `Medium` size is at least 640 px wide.
- `static/js/pages.js` loads the next pages. It needs `.list-head`, `.page-numbers`, `.next-page`, `[data-page]` and an ID on each item.
- The Content-Security-Policy blocks inline styles and inline scripts.
- `docs/todo/` is not in Git and is not part of this work. Do not commit it.

## Rules

### Large cover

- A new migration adds `topics.cover_large`, a text that can be NULL.
- For each post with a cover, the import saves the `Medium` image and writes its file name to `cover_large`. If the `Medium` image is less than 640 px wide, `cover_large` is NULL.
- A second import updates the field and makes no copies. It also fills the field for articles from an earlier import.
- An error with a large cover stops the import, the same as for other images. The trial import writes no files.

### Access

- The list, the counts, the years, the channel buttons and the article of the day use only the articles that the person can see.
- A closed or hidden channel must leave no sign. Its address `?channel=<ID>` gives the same answer as the ID of a channel that does not exist.

### Filters

- Addresses: `?channel=<ID>`, `?channel=other`, `?year=2013`. They work together and with `?page=2`.
- An empty value is the same as no value, because the year form can send one.
- These values give 404: a channel that is not `other` or a positive number, a year that is not four digits, a bad page, and a page after the last one.
- A correct filter without articles gives 200, the text «Таких статей нет.» and the link «Показать все» to `/articles/`. The filters stay on the page.
- If the person can see no articles at all, the page shows only the title and «Статей пока нет.», as now.
- Topic buttons, in this order: «Все», the three channels with the most articles, «Другое». Each channel button has the name of the channel and its count. «Другое» has the sum of all other channels. If two counts are equal, the channel with the smaller ID is first (my choice).
- «Другое» shows only if the person can see articles in more than three channels. If there are three or fewer, `?channel=other` is an empty result.
- The code has no fixed channel IDs. The three channels can be different for different people.
- The counts on the buttons are for all years, also when a year is selected.
- The open topic has `aria-current`. If the address has a channel that has no button, no topic is marked (my choice).
- The year list has «Все годы» and the years of the articles that the person can see, newest first. The year is in club time. If the year in the address is not in the list, add it as the selected value (my choice).
- A new filter opens page 1. The topic links keep the year. The year form keeps the topic. The page links keep both.

### List

- The order stays: newest publication first.
- A page has 24 articles. The topics of a channel stay at 25 on a page.
- The page numbers stay between the filters and the cards. The next page loads at the end of the list. `pages.js` does not change.

### Article of the day

- It shows only on page 1 without filters, above the page numbers and the cards.
- Candidates are the articles that have `cover_large`. If there are none, there is no block.
- The order is mixed but fixed. The site moves one step in it at each midnight in club time. No article comes again before all the others, if the set of candidates does not change.
- The article also stays in the usual list. This is different from the demo on purpose: if not, cards would move between pages each day.

### Appearance

- Follow the demo for the layout, on a wide screen and on a phone. Use the tokens of the site, not the values of the demo.
- Below the title «Статьи» is the text «283 статьи с 2007 года»: the count of all visible articles and the year of the oldest one. Filters do not change it. The noun has the correct plural form.
- The year is a `select` in a GET form. A script sends the form when the value changes. Without JavaScript, the form has the button «Показать»; with JavaScript, the button is not visible.
- On a phone, the row of topics scrolls to the side. The page itself never scrolls to the side.
- The large block has the photo, the mark «Из архива», the channel, title, excerpt, author, date and count of comments.
- A card has the cover (3:2), channel, title (maximum three lines), author, date and count of comments. It has no excerpt.
- In a card without a cover, the title is in a colored block in the place of the photo.
- The count of comments shows only if it is more than zero.
- The full card and the full large block open `/topics/<ID>/`, but each has only one link. The name of the channel is plain text. The focus outline is around the full card.
- The color of a channel is the same as its mark in the side menu. Text in this color has a contrast of at least 4.5:1. The usual `--channel-2` on white does not have it.
- Remove the styles of the old list that nothing uses.

### Out of scope

- An admin control for the large block, search, tags, and article topics that are separate from the channels.
- Changes to the page of an article, to the topic list of a channel, or to the demo.

## Validation Commands

- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: The import saves large covers
The database has the new field and the import fills it. See "Large cover". The section about the article import in the README says that an import after this release is necessary for the block «Из архива», and that the page works without it.
- [x] After an import, a photo larger than 1024 px has a 1024 px file in `cover_large`, a photo from 640 to 1024 px has its original there, and a photo less than 640 px wide has NULL
- [x] An import on data from an earlier import fills the field, and the next import changes nothing
- [x] `make wordpress-import` on the local database gives about 132 articles with `cover_large`, and each of these files exists

### Task 2: The page has filters and cards
The new list replaces the old one. See "Access", "Filters", "List" and "Appearance".
- [x] A guest, a member, a person in the group of a channel and an admin each see the correct articles, topic buttons, counts, years and total
- [x] Each filter works alone, with the other one and with page numbers. Bad values and empty results give the answers from the rules
- [x] Cards are correct with and without a cover, with zero comments and with HTML characters in the title
- [x] The page works with and without JavaScript, and has no horizontal scroll at 375, 800 and 1440 px

### Task 3: The page shows the article of the day
See "Article of the day". The tests give the date to the code and do not wait.
- [ ] The article changes at midnight in club time, and a full cycle shows each candidate one time
- [ ] The block is not there on page 2, with a filter or without candidates, and never shows an article that the person cannot see
- [ ] The block is correct at 375, 800 and 1440 px

## Post-Completion

- Run `/wordpress-import` from the new image on the server, first with `-trial`. It needs the schema `wordpress` and the directory `wordpress-files` there. Make a backup of the database first.
- Look at the page in Safari and on a real phone.
