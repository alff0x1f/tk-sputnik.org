ALTER TABLE posts
    ADD COLUMN parent_id bigint,
    ADD COLUMN reply_to_id bigint,
    ADD COLUMN send_key text,
    ADD CONSTRAINT posts_parent_fkey FOREIGN KEY (topic_id, parent_id) REFERENCES posts (topic_id, id),
    ADD CONSTRAINT posts_reply_to_fkey FOREIGN KEY (topic_id, reply_to_id) REFERENCES posts (topic_id, id),
    ADD CONSTRAINT posts_parent_check CHECK (parent_id < id AND reply_to_id < id AND (reply_to_id IS NULL OR parent_id IS NOT NULL));

CREATE INDEX posts_parent_id_idx ON posts (parent_id) WHERE parent_id IS NOT NULL;
CREATE UNIQUE INDEX posts_send_key_key ON posts (author_id, send_key) WHERE send_key IS NOT NULL;

COMMENT ON COLUMN posts.parent_id IS 'The first-level comment above a reply. Empty for the leader and for first-level comments';
COMMENT ON COLUMN posts.reply_to_id IS 'The reply of the same group that this reply answers. Empty if it answers the first-level comment';
COMMENT ON COLUMN posts.send_key IS 'The browser sends the same key again if it got no answer, so the message is saved only once';
COMMENT ON COLUMN posts.source IS 'Markdown of a topic, or plain text of a comment. Empty for a post from an old site, which nobody can edit';
