-- Two old forums can point to one channel, so the channels do not have the old ID.
CREATE TABLE phpbb_forums (
    phpbb_id   bigint PRIMARY KEY,
    channel_id bigint NOT NULL REFERENCES channels ON UPDATE CASCADE
);

COMMENT ON TABLE phpbb_forums IS 'Channels of the forums from the old site. It is empty before the first import';

CREATE TABLE phpbb_moved_topics (
    phpbb_id bigint PRIMARY KEY,
    topic_id bigint NOT NULL REFERENCES topics
);

COMMENT ON TABLE phpbb_moved_topics IS 'Old addresses of topics that moved to a different forum on the old site';
