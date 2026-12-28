CREATE TABLE events (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    author_id    bigint NOT NULL REFERENCES users,
    type         text NOT NULL CHECK (type IN ('lecture', 'training', 'competition', 'hike', 'other')),
    title        text NOT NULL,
    place        text NOT NULL,
    description  text NOT NULL,
    starts_on    date NOT NULL,
    ends_on      date NOT NULL,
    start_time   time,
    members_only boolean NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    deleted_at   timestamptz,
    CHECK (ends_on BETWEEN starts_on AND starts_on + 59)
);

CREATE INDEX events_ends_on_idx ON events (ends_on) WHERE deleted_at IS NULL;

COMMENT ON COLUMN events.ends_on IS 'Last day of the event, the same as starts_on for an event of one day';

CREATE TABLE event_people (
    event_id  bigint NOT NULL REFERENCES events,
    user_id   bigint NOT NULL REFERENCES users,
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, user_id)
);
