ALTER TABLE topics
    ADD COLUMN last_post_id bigint,
    ADD COLUMN last_post_at timestamptz;

COMMENT ON COLUMN topics.last_post_id IS 'The highest ID of the posts in the topic. Triggers on posts set it. Empty only while the topic has no posts';
COMMENT ON COLUMN topics.last_post_at IS 'Date of the post last_post_id. An imported post can have a new ID and an old date, so this is not always the newest date';

UPDATE topics t SET (last_post_id, last_post_at) =
    (SELECT p.id, p.created_at FROM posts p WHERE p.topic_id = t.id ORDER BY p.id DESC LIMIT 1);

CREATE INDEX topics_last_post_idx ON topics (last_post_at, last_post_id);

CREATE FUNCTION update_last_posts() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    touched bigint[];
BEGIN
    -- The tables old_posts and new_posts exist only for the operations that have them.
    IF TG_OP = 'INSERT' THEN
        SELECT array_agg(DISTINCT topic_id) INTO touched FROM new_posts;
    ELSIF TG_OP = 'DELETE' THEN
        SELECT array_agg(DISTINCT topic_id) INTO touched FROM old_posts;
    ELSE
        SELECT array_agg(topic_id) INTO touched
            FROM (SELECT topic_id FROM old_posts UNION SELECT topic_id FROM new_posts) p;
    END IF;

    -- Without the lock, two transactions that add posts to one topic do not see the posts of each other,
    -- and the lower ID can stay. The UPDATE is a separate statement, so it sees the posts from before the lock.
    PERFORM FROM topics WHERE id = ANY(touched) ORDER BY id FOR NO KEY UPDATE;
    UPDATE topics t SET (last_post_id, last_post_at) =
        (SELECT p.id, p.created_at FROM posts p WHERE p.topic_id = t.id ORDER BY p.id DESC LIMIT 1)
        WHERE t.id = ANY(touched);
    RETURN NULL;
END
$$;

CREATE TRIGGER posts_insert_last_post AFTER INSERT ON posts
    REFERENCING NEW TABLE AS new_posts
    FOR EACH STATEMENT EXECUTE FUNCTION update_last_posts();
CREATE TRIGGER posts_update_last_post AFTER UPDATE ON posts
    REFERENCING OLD TABLE AS old_posts NEW TABLE AS new_posts
    FOR EACH STATEMENT EXECUTE FUNCTION update_last_posts();
CREATE TRIGGER posts_delete_last_post AFTER DELETE ON posts
    REFERENCING OLD TABLE AS old_posts
    FOR EACH STATEMENT EXECUTE FUNCTION update_last_posts();
