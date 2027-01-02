# Topic archive and topic actions of admins

## Overview

Admins get actions for topics on the real site: pin, close the comments, move to a different channel, archive and delete.
Archived topics leave the usual lists, but all people can still read them. Deleted topics disappear for all people except
admins, who can restore them. The demo has showed this behaviour since the commit `5b9a877`.

The work is done when an admin can do each action from the page of a topic and undo it, and each page obeys the table of
visibility below.

The next pull request adds the mode «Разобрать» for many topics: `20270102-topic-sorting.md`. Do not build it here.

## Context

- Use the demo as the sample for the look, the texts and the icons: `static/demo/archive.js`, `static/demo/archive.css`,
  and the icons in `static/demo/home.js`. Do not change the demo, and do not load its files on the real site.
- `topics.pinned` and `topics.closed` exist, and the pages show them. No page can change them now.
- An article is a topic with the kind `article`. It is in the lists of its channel and in «Обсуждения» too.
- A person must not see a topic of a channel that is closed for them. The condition `visible` in
  `internal/channels/store.go` does this. An admin sees all channels, except the hidden ones.
- The trigger `update_last_posts` locks topics in the order of their IDs.
- The import from the old forum and from the old club site changes only the title (and the cover) of topics that exist.
  Thus the channel, the archive and the deletion stay after a new import. Do not change the import.
- The local database has about 7,500 topics and 280 articles.

## Rules

### Data

- New columns in `topics`: `archived_at`, `deleted_at`, `deleted_by`. The last two are both empty or both set. The
  reference to `users` follows a change of the ID, as the other references do.
- Deletion removes nothing from the database.
- The archive and the move do not change `pinned` and `closed`. Archived topics show no pin, and the pin does not change
  their order. When a topic returns from the archive, it is pinned or closed again, as before.
- Deletion does not change the archive: an archived topic is in the archive again after «Восстановить».

### Visibility

| Place | Archived | Deleted |
|---|---|---|
| Channel list, «Обсуждения», «Без ответов», all counts of topics in the menu and the tabs | no | no |
| Archive pages | yes | no |
| «Статьи», its filters and counts, the article of the day | yes | no |
| Links between articles and topics | yes | no |
| Topic page, `/posts/…`, old addresses `/forum/…` | opens | 404, but opens for admins |

- The column «Deleted» is for all people, admins included, except where the table says otherwise.
- Archived articles stay in «Статьи» because they are still useful.
- The server accepts no comment in a closed, archived or deleted topic. It does this check under the lock that
  `createComment` takes, so no comment can come after the action. A repeat of a comment that is already saved still
  returns the saved comment.

### Pages

- `/channels/{id}/archive/`: the archive of one channel, for all people who see the channel.
- `/topics/archive/`: the archive of all channels that the person can see.
- Both have the title «Архив», a link back to the list, 25 topics on a page and the text «Старые темы, которые мы убрали
  из общего списка. Их можно читать, но комментарии закрыты.» The newest last post is first. An empty archive shows
  «В архиве пока пусто.» (my choice)
- After the last topic of a channel and of «Обсуждения», there is a link «В архиве: 12 тем». It is on each page of the
  list (my choice). Without archived topics, there is no link. If all topics of a channel are in the archive, the channel
  shows «Тем пока нет.» and the link.
- `/admin/topics/`: «Удалённые темы» in the menu of the admin section. Each row has the title with a link, the channel,
  who deleted the topic, when, and the button «Восстановить». The last deleted topic is first, 25 topics on a page (my
  choice). Topics of hidden channels are not there, because nobody can open them (my choice).

### Topic page

- Only admins get the menu «⋯»:
  - usual topic: «Закрепить в канале» or «Открепить», «Закрыть комментарии» or «Открыть комментарии»,
    «Перенести в канал…», «В архив», «Удалить»;
  - archived topic: «Вернуть из архива», «Перенести в канал…», «Удалить»;
  - deleted topic: «Восстановить».
- An archived topic has the note «Тема в архиве. Её можно читать, но новые комментарии закрыты.»
- A deleted topic has the note «Тема удалена. Её видят только администраторы.» It has no other note.
- Archived and deleted topics have no comment field and no buttons for replies. The marks of new comments still work.
- «Удалить» asks for confirmation with the texts of the demo. After the deletion, the admin stays on the page of the topic.
- The menu closes with Escape and with a click outside it, and it works from the keyboard.

### Move

- «Перенести в канал…» opens a window with the channels in the order of the menu. Hidden channels are not there. The
  current channel is not a possible target.
- Each channel shows who sees it: «Все», «Только участники» or the name of the group.
- If the audience changes, the window shows a warning before the move: «Тему увидят все, включая гостей.», «Тему увидят
  все участники.» or «Тему увидят только участники группы «…» и администраторы.» (the last two texts are my choice)
- Usual, closed and archived topics can move. An archived topic stays in the archive, now of the new channel. A deleted
  topic must be restored first.
- The addresses of topics and posts do not change.

### Actions and undo

- All actions use one request: `POST /topics/actions`. It has the action, the IDs of the topics, the target channel for a
  move, and the ID of the user, as the comment form does. The next pull request adds more to this request.
- Only the owner and admins can use it. All other people get 404.
- The request is one transaction: if it fails, no topic changes. It locks the topics in the order of their IDs.
- The server changes only topics for which the action has a meaning and an effect, and skips the others. It returns the
  IDs of the changed topics. For a move, it also returns their old channels.
- One request can have 7,500 topics, also for the undo of a move from different channels.
- After an action, the script loads the page again and shows the result with «Отменить» for 10 seconds. It keeps the
  changed IDs in the tab together with the time of the first display, so a reload does not give more time. Then it removes
  them. A new action replaces the old one: only the last action can be undone.
- «Отменить» sends the same IDs with the opposite action. Topics that were in the target state before the action do not
  change.
- The undo of a move returns each topic to its own old channel, but only if the topic is still in the channel of the move.
- If nothing changed, the notice is «Ничего не изменилось.» without «Отменить» (my choice).
- There is no log of actions in the database.

### Errors

- A different user logged in on the same computer: 409 and «Вы вошли под другим именем. Обновите страницу.»
- The target channel is hidden or does not exist: 422.
- If the request fails or there is no connection, the page stays as it is and shows an error. It is safe to send the same
  action again.
- Without JavaScript, visitors see everything, but the actions do not work.

### Out of scope

Search for topics, a moderator role, a log of actions, permanent deletion, and a return from the archive because of a new
comment. Photos of a deleted topic still open by their direct address.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Archived and deleted topics have the correct place on each page

The migration, the table of visibility, the comments, the notes, the archive pages and the page «Удалённые темы». The
button «Восстановить» can wait for task 3.

- [x] Each cell of the table of visibility has a test, with a guest, a member and an admin where the result is different
- [x] No comment can be added to a closed, archived or deleted topic
- [x] Both archives show only topics of channels that the person can see, and the links to them have the correct count
- [x] «Удалённые темы» opens only for admins and shows who deleted each topic and when
- [x] A repeated import from each old site keeps the channel, the archive and the deletion of a topic, and a test shows this

### Task 2: The server does the actions

The request `POST /topics/actions` with all actions, their opposites and the errors.

- [x] The owner and admins can do each action, and guests and members get 404
- [x] Each action and then its opposite give the same state as before, also for pinned topics and for a move from different channels
- [x] The answer has only the topics that changed, and a failed request changes nothing
- [x] The undo of a move does not touch a topic that moved again later

### Task 3: Admins use the actions in the browser

The menu «⋯», the windows for deletion and move, «Восстановить» and the notice with «Отменить».

- [x] An admin can do and undo each action from the topic page, and restore a topic from «Удалённые темы»
- [x] The window for the move shows who sees each channel and warns about a different audience
- [x] «Отменить» disappears after 10 seconds, also if the page was loaded again
- [x] The menu, the windows and the notice work in a browser at 1280 px and 390 px, and with the keyboard
- [x] `AGENTS.md` has the traps that the code does not show, if there are any

## Post-Completion

- Check the menu and the windows on a real phone and in Safari.
- Look at the topics that the old forum pinned: about 28 topics have a pin.
