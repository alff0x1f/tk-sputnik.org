-- The last post of a topic at the moment when a member opened it for the first time. Later posts are new.
CREATE TABLE topic_visits (
    user_id      bigint NOT NULL REFERENCES users ON DELETE CASCADE ON UPDATE CASCADE,
    topic_id     bigint NOT NULL REFERENCES topics ON DELETE CASCADE ON UPDATE CASCADE,
    last_post_id bigint NOT NULL,
    PRIMARY KEY (user_id, topic_id)
);

CREATE INDEX topic_visits_topic_id_idx ON topic_visits (topic_id);

-- The new posts that a member saw.
CREATE TABLE post_reads (
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE ON UPDATE CASCADE,
    post_id bigint NOT NULL REFERENCES posts ON DELETE CASCADE ON UPDATE CASCADE,
    PRIMARY KEY (user_id, post_id)
);

CREATE INDEX post_reads_post_id_idx ON post_reads (post_id);
