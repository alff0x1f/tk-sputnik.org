# Default channels in the side menu

## Overview

The side menu shows all channels that a person can see. The import from the old forum added many channels, and some of them are old. Thus the menu is too long.

The admins will select the channels that are in the menu by default. Members then change their own menu on top of this selection. The unclear button «В меню» becomes a switch.

The work is done when an admin turns a channel on and it shows in the menus of guests and members, except the members who removed it.

## Context

- `channel_menu_removals` stores only the channels that a member removed. All other channels are in the menu, so each new or imported channel goes into every menu.
- Migrations `001` to `007` are already applied. Put the schema changes only in a new migration.
- The import from phpBB changes the IDs of users and channels. The references follow through `ON UPDATE CASCADE`, which migration `005` added.
- `visible` in `internal/channels` is the shared SQL condition for access. The admin pages have their own queries.
- The Content-Security-Policy blocks inline styles, and thus `style` attributes.
- For a check in a browser, use a separate PostgreSQL schema through `search_path` in `DATABASE_URL`. This keeps the data of the developer unchanged. Delete the schema after the check.

## Rules

### Data

- Each channel has a yes/no setting: in the menu by default. It is off for all existing, new and imported channels. The migration turns no channel on.
- A second import does not change the setting.
- `channel_menu_removals` becomes a table of personal choices: member, channel, and "in the menu" or "not in the menu". A member has a maximum of one choice for each channel. The existing removals stay as "not in the menu".
- Rename the table, because its name is no longer correct (my choice). Its references must still follow the changes of IDs. Its comment in the database must describe the new function.

### Contents of the menu

These rules apply in this order:

1. A channel that the person cannot see is never in the menu.
2. If the member made a choice for the channel, the choice applies.
3. If not, the default of the admins applies.

- A guest always gets the default.
- A change of the default applies from the next request to all people without a choice for that channel.
- Each click of a member stores a choice, also if it is the same as the default. Thus a channel that a member added stays in their menu after an admin turns it off by default.
- The order is still the order that the admins set.
- Until an admin turns a channel on, the menu of a person without choices has only «Все каналы».

### Public pages

- «Все каналы» stays the full catalog. Its order, search, tabs and the rules for the counts do not change. Only the contents of «В меню» change.
- A channel that is not in the menu still opens, and the search still finds it.
- The texts for empty lists do not change.

### Admin page

- Each row of `/admin/channels/` has the switch «В меню» for the default, together with «Выше», «Ниже» and «Скрыть».
- One click changes one channel, and the list opens again.
- A hidden channel also has the switch and keeps its setting. It is in no menu until an admin shows it again.
- The channel form does not have this setting. A save of the form does not change it.
- A guest and a member get 404 for the action. An unknown channel also gives 404.

### Switch

- The switch replaces the button «В меню» with the plus or the check mark. It is on «Все каналы», on the channel page and in the admin list, and it looks the same in all three places.
- It has the label «В меню» and a track with a knob. When it is on, the track is colored and the knob is on the right. When it is off, the track is gray and the knob is on the left. The label does not change.
- The full control, label included, is one button in a usual form. There is no JavaScript.
- It sends the state that the person wants, so a double click does not reverse the result.
- Screen readers get a switch with its state and the name of the channel, «В меню · Походы». The name does not change with the state.
- The keyboard focus is visible. The state is also clear without color and in the forced colors mode of the browser (my choice).
- Guests see no switches on the public pages, as now.
- Delete the styles of the old button if nothing uses them.

### Out of scope

A personal order of channels, a button that restores the default, an archive block on «Все каналы», and changes to `/demo/`.

## Validation Commands

- `make db`
- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: Default selection and personal choices

This task adds the migration, the new contents of the menu and the switch in the admin list and on the public pages. All the rules apply.

- [ ] the migration on a database with channels and removals keeps the removals and turns no channel on, and the choices follow a change of the user ID and the channel ID
- [ ] the menu and the tab «В меню» are correct for a guest, a member without choices, and a member who added one channel and removed another, before and after an admin changes the default; closed and hidden channels stay out
- [ ] an admin can turn the default on and off, a repeated request changes nothing, and a guest and a member get 404
- [ ] the switch replaces the old button in all three places and gives its state and the name of the channel to screen readers
- [ ] the public and admin pages are checked in a browser at widths of 375, 800 and 1440 pixels, with names of 40 characters and without horizontal scroll

## Post-Completion

- After the update, the menu has no channels for guests and for members without choices. An admin must turn on the necessary channels in `/admin/channels/` immediately.
