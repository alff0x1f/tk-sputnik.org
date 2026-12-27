# Home page, login and admin section

## Overview

The first working version of the tourism club site: a home page, registration and login, and an `/admin/` section with a list of users. The owner and the admins use the section to see who is registered. The owner also gives the admin role to other users.

The work is done when the first registered user sees «Управление», finds a different user in the list and makes that user an admin, and a usual member cannot find out that the section exists.

## Context

- The home page and the login are already written and checked in a browser, but they are not committed. They are in the working tree of the branch `feat/home-page`. Do not write them again and do not revert them.
- The migration `001_users.sql` is already applied to the local database, which has two users. Thus, put schema changes only in a new migration file. Do not change `001`.
- The style reference is `http://127.0.0.1:8010/demo/`. Its sources are in `internal/demo` and `static/demo`. It is only a reference. Do not change it.
- For a check in a browser, use a separate PostgreSQL schema through `search_path` in `DATABASE_URL`. This keeps the data of the developer unchanged. Delete the schema after the check.

## Rules

### Home page and login (already done, keep this behaviour)

- The logo and the menu are on the left. The heading «Главная» and the button «Войти» are in the center. The calendar is on the right, as in the demo. The main part is empty for now, and the calendar has no events.
- On a phone, the calendar is below the heading. The menu and the logo are at the top.
- There is only a light theme, because the dark blue logo is not visible on a dark background.
- Login and registration open in a dialog on the home page and need JavaScript. The fields are nickname and password. There is no email.
- After login, the nickname and «Выйти» replace «Войти».
- A session lasts one year, and a visit extends it. A person must stay logged in while they open the site at least once a year.

### Roles

- There are three roles: «Владелец» (owner), «Админ» (admin), «Участник» (member).
- The owner is the first registered user. There is never more than one owner. The database guarantees this, even if two people register at the same time in an empty database. In that case, both registrations are successful, and one of the two people becomes the owner.
- If there are users already, the oldest account (the smallest id) becomes the owner.
- Only the owner gives and removes the admin role. The interface cannot remove, transfer or change the owner role.
- A new role is effective from the next request, without a new login.

### Access

- Only the owner and the admins see the `/admin/` section. A guest and a member get 404 for each address in `/admin/`, including addresses that do not exist and POST requests.
- One common check protects the full section, so that a new page cannot stay open by mistake.
- If the role cannot be read from the database, there is no access.
- If an admin who is not the owner sends a request to change a role, the answer is 404 and nothing changes (my choice).

### Menu

- Site menu: «Главная». The owner and the admins also see «Управление», a link to `/admin/`.
- Section menu: «‹ На сайт» and «Пользователи». Do not show the site menu in the section. The logo opens the home page.
- `/admin/` redirects to `/admin/users/`.
- The left column, the colors and the header with the nickname and «Выйти» are the same as on the home page. The section has no calendar, and the table uses the full width.
- On a phone, the menu is in one row with the logo. If there is not sufficient space, the items have no icons.

### Page «Пользователи»

- Columns: «Никнейм», «Регистрация», «Был на сайте», «Роль». The number of found users is next to the heading.
- New users are at the top, with 50 users on a page. An incorrect page number, or a number after the last page, gives 404 (my choice).
- The search finds a part of a nickname and ignores case, also for Cyrillic. It treats `%` and `_` as usual characters. The search works without JavaScript. The query stays in the address, also when the user goes to a different page of the list.
- If the search finds no users, the page says this and gives a link to clear the search.
- Dates use Ufa time, in the format «28 дек 2026». «Был на сайте» shows «сегодня», «вчера» or a date. If there was no visit after the update, show a dash (my choice).
- A visit is each opening of a site page after login, and also the login and the registration. Record the first visit of each calendar day in Ufa time, not more than once a day for each user. A write error does not prevent the opening of the page.
- Only the owner sees the buttons «Сделать админом» and «Убрать из админов». The row of the owner has no button. A confirmation is not necessary, because the action is easy to undo (my choice).
- After a click, the owner goes back to the same page of the list with the same search. A second click or an out-of-date page does not give an error.
- On a phone, each user is a short block and not a row of a wide table. There is no horizontal scroll.

### Out of scope

Blocking of users, password reset and password change, ending the sessions of other users, transfer of the owner role, an action log, a limit on login attempts.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Home page and login

The code is ready in the working tree. Check it and commit it separately from the admin section: `feat: add home page and login`.

- [x] the home page shows the logo, the menu, the heading and the calendar on the right
- [x] registration, login and logout work in the dialog
- [x] a visit extends the session for one year
- [x] all this work is in one commit, and the working tree is clean

### Task 2: Roles and the closed section

This task adds the roles, the owner, the `/admin/` section with its own menu, and the record of the last visit. The rules "Roles", "Access" and "Menu" apply. For now, the page «Пользователи» can show only the heading.

- [x] the first user of an empty database becomes the owner, and registrations at the same time give exactly one owner
- [x] in a database with users, the oldest account becomes the owner
- [x] a guest and a member get 404 for all `/admin/` addresses and do not see «Управление»
- [x] the owner and an admin can go from the home page to the section and back
- [x] the first visit of a day is recorded in the database, and the next visits on the same day do not write to it

### Task 3: List of users and the admin role

This task adds the full page «Пользователи», as the rules above specify. The README says that on a new site the owner must register immediately after the launch.

- [x] an admin sees the list, searches by nickname and goes through the pages, but does not see the role buttons
- [x] the owner gives and removes the admin role, and the change is effective from the next request
- [x] a request from a person who is not the owner, or an attempt to change the owner role, changes nothing
- [x] the page is checked in a browser at widths of 375, 800 and 1440 pixels, with a long nickname (30 characters) and an empty search

## Post-Completion

- On a new site, register the owner account immediately after the launch, before other people know the address. If not, a stranger becomes the owner.
- Make sure that the correct account is the owner in the local database.
- Make sure that the proxy sends `X-Forwarded-Proto: https`. Without it, the session cookie does not get the `Secure` flag.
- Before the public launch, add a limit on login and registration attempts.
