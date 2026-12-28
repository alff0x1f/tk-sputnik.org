CREATE TABLE groups (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX groups_name_key ON groups (lower(name));

CREATE TABLE group_members (
    group_id bigint NOT NULL REFERENCES groups ON DELETE CASCADE,
    user_id  bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    PRIMARY KEY (group_id, user_id)
);

CREATE INDEX group_members_user_id_idx ON group_members (user_id);

CREATE TABLE channels (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        text NOT NULL,
    description text NOT NULL,
    position    bigint NOT NULL,
    audience    text NOT NULL CHECK (audience IN ('all', 'members', 'group')),
    -- There is no ON DELETE action: a group that a channel uses must stay.
    group_id    bigint CONSTRAINT channels_group_id_fkey REFERENCES groups,
    created_at  timestamptz NOT NULL DEFAULT now(),
    hidden_at   timestamptz,
    CHECK ((audience = 'group') = (group_id IS NOT NULL)),
    -- A deferrable constraint is checked after the statement, so one UPDATE can exchange two positions.
    CONSTRAINT channels_position_key UNIQUE (position) DEFERRABLE
);

CREATE UNIQUE INDEX channels_name_key ON channels (lower(name));
CREATE INDEX channels_group_id_idx ON channels (group_id);

CREATE TABLE channel_menu_removals (
    user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    channel_id bigint NOT NULL REFERENCES channels ON DELETE CASCADE,
    PRIMARY KEY (user_id, channel_id)
);

COMMENT ON TABLE channel_menu_removals IS 'Channels that members removed from their side menu. All other channels are in the menu';
