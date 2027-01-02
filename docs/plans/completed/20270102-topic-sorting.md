# Mode «Выбрать темы» for many topics

## Overview

The old forum left about 7,500 topics, and most of them had no new post after 2015. Admins need to close, move, archive or
delete many of them at once. This plan adds the mode «Выбрать темы» to the lists of topics: checkboxes, two filters and a bar
with actions.

The work is done when an admin can put all old topics of «Барахолка» (about 2,000) into the archive with one action and
undo it.

## Context

- **This plan needs the finished work of `20270102-topic-actions.md`.** Before you start, make sure that it is in the
  current branch. Compare this plan with its code, and correct the plan if the code is different.
- The actions, the undo, the notice, the window for the move and `POST /topics/actions` come from that work. Use them here.
- I compared this plan with the code of `20270102-topic-actions.md` (pull request #70). The code is different in these
  points, and this work must extend it:
  - The texts of the notices, of the windows and of the warnings about the audience are only for one topic. This work adds
    the texts for many topics. The number in a notice is the number of topics that changed.
  - In the request, `channel` is the target of a move. Thus the channel of the list needs a different name.
  - The window for the move compares the audiences of two channels, on the server. Here the browser compares them, because
    the selected topics can be in different channels. In a list of all channels, each channel is a possible target.
  - The usual lists load the next page during the scroll (`static/js/pages.js`). The mode must not do this, because the
    selection is only for the open page.
  - `selectTopics` always reads 25 topics and has one argument for the condition.
- The demo `static/demo/archive.js` and `static/demo/archive.css` is the sample for the look and the texts, but not for the
  filter by year. Do not change the demo.
- A page number after the last page gives 404 in the usual lists.

## Rules

### The mode

- A menu «⋯» is at the right side of the header in a channel, in «Обсуждения», in the archive of a channel and in the archive of all
  channels. It looks and works as the menu on the topic page. The item «Выбрать темы» opens the mode. Only admins see this
  item, and an empty list does not have it.
- On a channel page, members also have the item «Показывать в боковом меню» or «Убрать из бокового меню» there, also when
  the channel is empty. It works without JavaScript. It replaces the switch «В меню», which stays on «Все каналы».
- A menu without items is not there. Thus a guest never sees it.
- This menu replaced the button «Разобрать» after the two tasks were done. The demo still has the button.
- The mode is a usual page with parameters in the address, so Back and reload work. If a person who is not an admin opens
  such an address, they get 404 (my choice).
- From the tab «Без ответов», the item opens the mode for all topics with the filter «Без ответов» (my choice).
- The mode shows 100 topics on a page. The order is the same as in the usual list.
- Articles are in the mode too. After the archive, they stay in «Статьи».
- In this mode, a click on a row changes its checkbox. The title is not a link, as in the demo.

### Filters

- «Последнее сообщение»: «Любой год» is the default. Then come the years that the last posts of this list have, from the
  newest one, with the number of topics: «2015 и раньше · 1975». Years without a last post are not there.
- The number counts the topics of this list with a last post in that year or before. It ignores the filter by replies.
- A year is a year in the time zone of the club.
- Replies: «Любое число ответов» (default), «Без ответов», «Не больше одного ответа».
- If no topic agrees with the filters, the page shows «Нет тем с такими условиями.»

### Selection

- «Все на странице» selects the topics of the open page. If there are more pages, «Выбрать все 1975 тем» appears then. It
  selects all topics that agree with the current filters.
- If the admin then clears one checkbox, only the other topics of the open page stay selected (my choice).
- The selection is only for the open page. A different page or a different filter clears it.
- The bar at the bottom stays on the screen. It shows «Выбрано: 12 тем» or «Выберите темы», and the buttons «Закрыть»,
  «Перенести», «В архив», «Удалить», «Готово». In an archive, «Вернуть из архива» replaces «Закрыть» and «В архив».
- Without a selection, only «Готово» is active. It returns to the usual list.

### Actions

- For «Выбрать все», the request has no IDs. It has the channel (or all channels), the part (usual topics or the archive),
  both filters and the number of topics that the admin saw.
- If this number is different at the moment of the action, the server answers 409 with «Список изменился. Обновите
  страницу.» and changes nothing. The number includes topics for which the action has no effect.
- «Удалить» always asks for confirmation with the number of topics. After «Выбрать все», each action asks for it. The
  window for the move is the confirmation of a move, and it also shows the number (my choice).
- Other actions start immediately. All actions can be undone for 10 seconds.
- For a move from «Обсуждения», the topics can have different audiences. The window warns if at least one selected topic
  gets a different audience. After «Выбрать все» in a list of all channels, it always shows who will see the topics (my
  choice).
- After an action, the admin stays in the mode with the same filters. If the open page does not exist any more, the site
  opens the last page, not 404. If the year of the filter has no topics any more, the filter stays and shows the empty
  text (my choice).
- After an error, the selection stays.

### Out of scope

Search for topics, a selection across some pages, and pins for many topics at once.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Admins see the mode with filters

The way to the mode, the page of the mode for all four lists, the filters and the pages. The selection can wait for task 2.

- [x] The mode opens from each of the four lists for admins, and other people do not see the item and get 404
- [x] The years and their numbers are correct, also for a last post near midnight on New Year in the time zone of the club
- [x] Both filters work together and stay in the address on each page
- [x] A page number after the last page opens the last page in this mode

### Task 2: Admins change many topics at once

The selection, the bar, the confirmations and «Выбрать все» in the request.

- [x] An admin can do each action of the bar for selected topics and for «Выбрать все», and undo it
- [x] «Выбрать все» changes only the topics that agree with the filters, and changes nothing if the number is different
- [x] An archive of 2,000 topics and its undo work in one action each
- [x] The selection, the bar and the confirmations work in a browser at 1280 px and 390 px, and with the keyboard

## Post-Completion

- Check the mode on a real phone and in Safari.
- Decide which old topics go to the archive, and do it on the real site. Make a copy of the database before that.
