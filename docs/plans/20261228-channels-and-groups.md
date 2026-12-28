# Channels and groups

## Overview

A list of the channels of the club, for example «Походы» and «Снаряжение». The channels will hold the forum topics later. Each person sees only the channels that are open to them, and each member selects the channels for their own side menu. The owner and the admins manage the channels and the groups of users.

The work is done when an admin makes a group, adds a member to it and gives it a channel. That member must see the channel in the list and in the side menu. A guest and a member who is not in the group must not find it anywhere.

## Context

- The visual reference is `/demo/#channels`. Its sources are `renderChannels` in `static/demo/home.js` and the `.channel-*` rules in `static/demo/home.css`. It is only a reference. Do not change it.
- The migrations `001` to `003` are already applied. Put the schema changes only in a new migration, `004_channels.sql`.
- The Content-Security-Policy of the site blocks inline styles, and thus `style` attributes.
- `internal/events` is the pattern for the shared access condition (`visible`), the forms, the answers with 404 and the origin check. `internal/admin` is the pattern for the closed section.
- The public pages get the user from two different router groups in `internal/app/app.go`. The menu must work in both.
- `internal/app/app_test.go` uses a fake database that can only do `Ping` and `Query`.
- For a check in a browser, use a separate PostgreSQL schema through `search_path` in `DATABASE_URL`. This keeps the data of the developer unchanged. Delete the schema after the check.

## Rules

### General

- The pages come from the server. There is no new JavaScript. All actions are usual links and forms.
- The public pages are in a new package, `internal/channels`. The admin pages are in `internal/admin`.

### Data

- A group has a name and a list of users. A user can be in many groups.
- A channel has a name, a description, a position, an audience and a time when it was hidden. The audience is one value: all, members, or one group. The database refuses a group audience without a group, and a group with a different audience.
- The names of channels are unique without regard to letter case. The same rule applies to the names of groups. A hidden channel keeps its name.
- The database stores the channels that a member removed from their menu, not the channels in the menu. Thus, a new channel shows in the menus of all people who can see it.
- The migration adds five channels in this order, with the audience «Все» and with the descriptions from `channelInfo` in `static/demo/home.js`: «Походы», «Снаряжение», «Школа туризма», «Жизнь клуба», «Велотуризм».

### Access

- A guest sees the channels for all. A member also sees the channels for members and the channels of their groups. The owner and the admins see all channels that are not hidden, also without membership in the group.
- A hidden channel is only in `/admin/`. Its public address gives 404 to all people, admins included.
- One SQL condition holds these rules. Each public query on channels uses it, the menu included.
- A change of the group members, the audience or the role applies from the next request.
- The name of a closed channel must never be in a page for a person who cannot see the channel. The counts must not include it.
- An unknown, hidden or closed channel gives 404. A `POST` from a guest also gives 404.
- If the session cannot be read, the channel pages give 500, as the event pages do.

### Public pages

| Address | Page |
|---|---|
| `GET /channels/` | All channels that the person can see |
| `GET /channels/?tab=menu` | The channels in the menu of the member |
| `GET /channels/?q=поход` | Search, together with the open tab |
| `GET /channels/12/` | One channel |
| `POST /channels/12/menu` | Add to the menu or remove from it |

- The heading of the list is «Все каналы». The channels are in the order that the admins set.
- A row has the colored mark, the name and the description. A closed channel also shows «Только участники» or the name of its group.
- Members see the tabs «Все» and «В меню» with counts, and the button «В меню» in each row. The button shows if the channel is in the menu now. Its label for screen readers is «Добавить в меню · Походы» or «Убрать из меню · Походы».
- Guests see no tabs and no buttons. For them, `tab=menu` shows the full list (my choice).
- The search looks in the name and the description, without regard to letter case. It is a form with the button «Найти». The special characters of `LIKE` have no special function. The counts in the tabs are for the search results, as in the demo (my choice).
- The button sends the state that the person wants, so a double click does not reverse the result. After a click in the list, the same tab and search open again. After a click on the channel page, the channel page opens again. An address from the form must not send a person to a different site.
- If the search finds nothing, the page shows «Каналы не найдены.». If the menu of a member is empty, the tab «В меню» shows «Выберите каналы на вкладке «Все», чтобы добавить их в меню.». If there are no channels at all, the page shows «Каналов пока нет.» (my choice).
- The channel page shows the name, the description, the audience, the button «В меню» for members, and the text «Тем пока нет.».
- The mark has one of the five colors from the demo. The channel ID selects it, so the color stays the same when the order changes. Put the colors in `static/css/tokens.css`.

### Side menu

- After «Календарь», the menu of all public pages has a separate block: «Все каналы», then the channels of the person in the order of the admins. A guest sees all channels for all.
- The open page is marked. If the open channel is not in the menu, «Все каналы» is marked (my choice).
- Middleware loads the channels on each `GET` request for a public page, after `auth.LoadUser`, and puts them in the request context. `ui.SiteSide` reads them there. The type of a menu item is in `ui`, because `ui` must not import `channels`. The home, event and profile handlers do not change.
- If the menu query fails, the site writes a log record and shows the page with «Все каналы» only. The menu must never be the cause of error 500.
- The admin section, the static files, `/healthz` and the demo do not make this query.

### Admin pages

| Address | Page |
|---|---|
| `/admin/channels/` | All channels, hidden ones included |
| `/admin/channels/new`, `/admin/channels/12/edit` | Channel form |
| `/admin/groups/` | Groups with the number of members, and a form for a new group |
| `/admin/groups/3/` | Name, members and deletion of a group |

- The admin menu gets «Каналы» and «Группы» after «Пользователи», on all admin pages. `/admin/` still opens the users.
- The channel list shows the audience of each channel and marks the hidden ones. It has the buttons «Выше», «Ниже», «Скрыть» or «Показать», and a link to the form.
- «Выше» and «Ниже» exchange the channel with its neighbor in this list, hidden channels included. The first channel has no «Выше», and the last one has no «Ниже». Two moves at the same time must not break the order.
- A new channel goes to the end of the list. A channel that is hidden and shown again keeps its position.
- An admin can edit a hidden channel (my choice). There is no permanent deletion of channels, because they will hold topics.
- Channel form: «Название» is required, with a maximum of 40 characters. «Описание» is optional, with a maximum of 200 characters. «Кто видит» is one list: «Все» (default), «Только участники», then the groups by name. The note below it is «Владелец и админы видят все каналы».
- The name of a group is required, with a maximum of 40 characters.
- An admin adds a member by nickname, without regard to letter case. An unknown nickname gives «Такого пользователя нет». A second addition of the same person changes nothing and is not an error (my choice). Each member has the button «Убрать».
- A group that a channel uses cannot be deleted, also if the channel is hidden. The page shows the names of these channels in place of the delete button. A direct request must not delete the group, and must not open its channels to other people.
- Spaces at the start and the end of names are removed, and a name of spaces only is empty.

### Errors

- A form with an error opens again with status 422, a message near the incorrect field and all the typed data. This includes a name that is already used, and a group that was deleted while the form was open.
- Text that PostgreSQL cannot hold (a zero byte or incorrect UTF-8) must not cause error 500, also in the search.
- If the main query of a page fails, the answer is 500 and there is a log record.

### Out of scope

Topics and all their data: counts, the latest topic, unread marks, the tab «С непрочитанными» and «Новая тема». Groups for events, requests to join a group, many groups for one channel.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Groups in the admin section

This task adds the migration with all the tables of the plan, the group pages and the new admin menu. The rules "Data", "Admin pages" and "Errors" apply. Show «Каналы» in the menu only when its page exists.

- [ ] the migration works on a database with users and events, and adds the five channels
- [ ] an admin can add and rename a group, and add and remove its members by nickname
- [ ] incorrect and repeated names and unknown nicknames give 422 and keep the typed data
- [ ] a group that a channel uses, hidden or not, cannot be deleted, and the page names the channel
- [ ] a guest and a member get 404 for each address and each action

### Task 2: Channels in the admin section

This task adds the channel list and the channel form. The rules "Admin pages" and "Errors" apply.

- [ ] an admin can add and edit a channel with each type of audience
- [ ] «Выше», «Ниже», «Скрыть» and «Показать» work, and the order stays correct after moves at the same time
- [ ] each limit, a repeated name and a deleted group give 422 and keep the typed data
- [ ] a guest and a member get 404 for each address and each action

### Task 3: Public channels and the side menu

This task adds the public pages, the personal menu and the menu middleware. The rules "Access", "Public pages" and "Side menu" apply.

- [ ] tests for a guest, a member, a group member and an admin show the correct channels in the list, the counts, the search, the menu and at the direct address
- [ ] a member changes only their own menu, a double click is safe, and the same tab and search open again
- [ ] the menu shows on the home, calendar, event, profile and channel pages, and these pages open when only the menu query fails
- [ ] the public and admin pages are checked in a browser at widths of 375, 800 and 1440 pixels, with names of 40 characters and without horizontal scroll

## Post-Completion

- Registration is open to all, so any person can register and see the channels for «Только участники». Use a group for a channel that must be private.
- Make the real groups and check the names and the descriptions of the five channels before you tell the club.
