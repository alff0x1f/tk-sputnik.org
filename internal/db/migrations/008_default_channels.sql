ALTER TABLE channels ADD COLUMN in_menu boolean NOT NULL DEFAULT false;

COMMENT ON COLUMN channels.in_menu IS 'The channel is in the side menu of guests and of members without their own choice';

ALTER TABLE channel_menu_removals RENAME TO channel_menu_choices;
ALTER TABLE channel_menu_choices RENAME CONSTRAINT channel_menu_removals_pkey TO channel_menu_choices_pkey;
ALTER TABLE channel_menu_choices RENAME CONSTRAINT channel_menu_removals_user_id_fkey TO channel_menu_choices_user_id_fkey;
ALTER TABLE channel_menu_choices RENAME CONSTRAINT channel_menu_removals_channel_id_fkey TO channel_menu_choices_channel_id_fkey;

-- The old rows are removals. A new row must always give its value.
ALTER TABLE channel_menu_choices ADD COLUMN in_menu boolean NOT NULL DEFAULT false;
ALTER TABLE channel_menu_choices ALTER COLUMN in_menu DROP DEFAULT;

COMMENT ON TABLE channel_menu_choices IS 'Channels that members added to their side menu or removed from it. Without a row, channels.in_menu applies';
