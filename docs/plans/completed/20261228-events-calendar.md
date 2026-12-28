# Events calendar

## Overview

A calendar of club events: lectures, training, competitions and hikes. Each logged-in member can add an event and mark «Пойду». Guests can look at the events, so new people can find the club and come.

The work is done when a member adds an event of some days, a different member finds it in the month and clicks «Пойду», a guest sees it without the nicknames of the people who go, and the home page shows it in the small calendar and in «Ближайшие события».

## Context

- The visual reference is `/demo/#calendar`. Its sources are `static/demo/calendar.js`, `static/demo/home.js`, `static/demo/home.css` and `internal/demo/home.html`. It is only a reference. Do not change it.
- The migrations `001` and `002` are already applied. Put the schema changes only in a new migration, `003_events.sql`.
- The Content-Security-Policy of the site blocks inline styles, and thus `style` attributes. The demo uses them to position the event bars. Use CSS classes for the column, the length and the row of a bar.
- The home page does not use the database now, and `internal/app/app_test.go` opens it with a fake database that can only do `Ping`.
- On a phone, the CSS hides the full right column of the home page.
- After a login, the script reloads the open page. Thus, the address stays the same.
- For a check in a browser, use a separate PostgreSQL schema through `search_path` in `DATABASE_URL`. This keeps the data of the developer unchanged. Delete the schema after the check.

## Rules

### General

- The pages come from the server. There are no event dialogs and no new JavaScript. All actions are usual links and forms.
- The code is in a new package, `internal/events`, in the style of `internal/admin`. The small calendar stays in `internal/home`, which gets its events from `internal/events`.
- The site menu gets the item «Календарь», a link to `/events/`. It is marked as open on all pages of the section.
- "Today" is the date in Ufa. An event has ended when its last day (or its only day) is before today.
- Events are in the order: first day, then the longer event, then the time. Events without a time are before events with a time (my choice).

### Addresses

| Address | Page | Access |
|---|---|---|
| `/events/` | The current month | all |
| `/events/?month=2027-01` | The selected month | all |
| `/events/12/` | One event | all, or members only |
| `/events/new?date=2027-01-16` | A new event | members |
| `/events/12/edit` | Edit and delete | author, owner, admins |

- An incorrect month, and an unknown, hidden or deleted event, give 404.
- A guest who opens `/events/new` sees a request to log in, with status 200. After the login, the form opens with the same date.
- An incorrect or past `date` in the address is ignored, and the form shows today (my choice).
- After an event is saved, its page opens. After an event is deleted, the month of its first day opens (my choice).

### Event fields

- «Тип»: «Лекция», «Тренировка», «Соревнование», «Поход», «Другое», in this order. The first type is the default.
- «Название» and «Место встречи» are required, with a maximum of 80 characters each. A value of spaces only is empty.
- «Описание» is optional, with a maximum of 1000 characters. It is plain text and keeps line breaks. A line break is one character, although browsers send two.
- The first day is required. The last day and the start time are optional.
- The last day cannot be before the first day.
- An event lasts 60 days or less, and the first and the last day both count. The error is «Событие не может длиться больше 60 дней».
- A new event cannot start before today. This limit does not apply to an edit, so the author can correct an event that has started or ended.
- «Кто видит»: «Все» (default) or «Только участники».
- The server checks all the limits. If there is an error, the form opens again with status 422, a message near the incorrect field and all the typed data.
- Text that PostgreSQL cannot hold (a zero byte or incorrect UTF-8) must not cause error 500.

### Access

- Each logged-in member can add events. The author can edit and delete their own events. The owner and the admins can edit and delete all events.
- A guest sees all the data of an open event, including the organizer and the number of people. The nicknames of the people who go must never be in a page for a guest.
- For a guest, a members-only event does not exist: its address gives 404, and it is not in the month, in the small calendar or in «Ближайшие события». A change of «Кто видит» is effective from the next request.
- Any request without the necessary right gives 404 and changes nothing. This includes all POST requests from a guest.
- One shared SQL condition selects the events that a person can see. It checks «Кто видит» and the deletion. The month page, the event page, the home page and all the actions use it, so that a new query cannot show a hidden event by mistake.

### Participation

- The author goes automatically when the event is created, and can cancel.
- A person is in the list of an event only once. The database guarantees this. A second click on «Пойду» or «Отменить» does not give an error.
- «Пойду» and «Отменить» work until the end of the last day. A later request from an out-of-date page changes nothing and opens the event page (my choice).
- After a click, the person goes back to the page where they clicked: the event or the same month.

### Delete

- «Удалить» is on the edit page. It first shows a small confirmation, made with plain HTML and no JavaScript.
- The delete hides the event from all people, including the author and the admins. The row and its list of people stay in the database, with the time in `deleted_at`. There is no restore button.

### Month page

- The top row has the previous and next buttons, the name of the month, «Сегодня», the colors of the types and «Добавить событие».
- The grid starts on Monday and also shows the days of the adjacent months that complete the weeks. Events are bars with the color of their type. A long event continues across days and weeks. Bars of events that ended are gray.
- A week has a maximum of three rows of bars. If a day has more events, it shows «Ещё N».
- «Ещё N» goes to the first hidden event of that day in the list below the grid. If that event is not in the open month, the link opens its month (my choice).
- A member can click a day, today or later, to open the form for a new event with this date. A guest does not see any buttons to add an event.
- The list below the grid shows all events that have at least one day in the month, grouped by the first day. Each event has its type, title, dates, time, place and number of people. An event that has not ended has «Пойду», or «Вы идёте» with a way to cancel, for a member.
- If there are no events, the list says «В этом месяце событий нет.»
- On a phone, the list is the main part. The grid is small: days with color marks and without titles. A click on a day with events goes to its first event in the list (my choice).

### Event page

- It shows the type, title, dates, time, place, description, organizer and people: «Идут» with the number, and the nicknames for members.
- A member sees «Пойду», or «Вы идёте» and «Отменить». A guest sees «Войдите, чтобы отметиться».
- After the event ends, there is no button, and «Участвовали» replaces «Идут».
- A person who can edit the event sees a link to the edit page.

### Home page

- The small calendar marks the days with events. A click on such a day opens the month page at the first event of that day in the list.
- «Ближайшие события» is below the small calendar. It shows the next three events that have not ended, including events that continue now. Each one is a link to its page.
- On a phone, «Ближайшие события» is in the main part of the home page, because the right column is hidden (my choice).

### Errors and styles

- If the database fails, the pages of the section and the home page answer with status 500, as the admin section does. They must not show an empty calendar.
- The colors of the types and the styles of the grid come from the demo. Colors are in `static/css/tokens.css`.

### Out of scope

Repeated events, a limit on the number of people, notifications, comments, photos, export to other calendars, search, type filters, a «Отменено» mark, a restore button, visibility by link or for selected people.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Create and open an event

This task adds the tables, the form for a new event, the event page and the shared condition for access. The rules "Event fields" and "Access" apply. `/events/` can be a simple page for now.

- [x] a member creates an event, its page opens, and the author is in the list of people
- [x] each limit of the form gives 422 with a message and keeps the typed data, and the date limits are correct at midnight in Ufa
- [x] a guest opens an open event without nicknames in the page, and gets 404 for a members-only event
- [x] a guest at `/events/new` sees the request to log in and cannot create an event with a direct POST

### Task 2: Participation, edit and delete

This task adds all the actions on an event page. The rules "Participation", "Delete" and "Access" apply.

- [x] a member can go and cancel, a double click adds one person, and an event that ended does not change
- [x] the author, the owner and an admin can edit and delete an event, and other people get 404 for each of these requests
- [x] a deleted event gives 404 to all people, and its row and its list of people are in the database

### Task 3: Month page

This task adds the grid, the list and the menu item. The rules "Month page" apply.

- [x] events across weeks and months, and more than three events in a day, are shown correctly in the grid
- [x] hidden and deleted events are not in the grid, in the list or in the number of «Ещё N»
- [x] «Ещё N», a click on a free day and «Пойду» in the list open the correct page and month
- [x] the page is checked in a browser as a guest and as a member at widths of 375, 800 and 1440 pixels, with titles of 80 characters and without horizontal scroll

### Task 4: Events on the home page

This task connects the home page to the events. The rules "Home page" and "Errors and styles" apply.

- [x] the small calendar marks the correct days, also for events across months, and each marked day opens the correct event in the list
- [x] «Ближайшие события» shows the next three events, also on a phone
- [x] a guest does not see members-only events on the home page, and nobody sees deleted events
- [x] a database failure gives status 500 on the home page

## Post-Completion

- Add some real events before you tell the club about the calendar.
- Registration is open to all, so any person can register and see the events for «Только участники». Tell the organizers about this.
- To restore a deleted event, set its `deleted_at` to `NULL` in the database.
