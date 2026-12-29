ALTER TABLE users ADD COLUMN wordpress_id bigint UNIQUE;

COMMENT ON COLUMN users.password_hash IS 'Empty for an author from the old forum or the old club site, who cannot log in';
COMMENT ON COLUMN users.wordpress_id IS 'ID on the old club site. Empty for its authors who are also users of the old forum';

ALTER TABLE topics
    ADD COLUMN kind text NOT NULL DEFAULT 'discussion' CHECK (kind IN ('discussion', 'article')),
    ADD COLUMN cover text,
    ADD COLUMN wordpress_id bigint UNIQUE;

CREATE INDEX topics_articles_idx ON topics (id) WHERE kind = 'article';

COMMENT ON COLUMN topics.cover IS 'Name of the small image in the directory of article files';
COMMENT ON COLUMN topics.wordpress_id IS 'ID of the post on the old club site';

-- The old club site gave IDs to its posts and to its comments separately, so they can be equal.
ALTER TABLE posts
    ADD COLUMN wordpress_id bigint UNIQUE,
    ADD COLUMN wordpress_comment_id bigint UNIQUE,
    DROP CONSTRAINT posts_check1,
    ADD CONSTRAINT posts_origin_check CHECK (num_nonnulls(source, phpbb_id, wordpress_id, wordpress_comment_id) = 1);

COMMENT ON COLUMN posts.source IS 'Markdown. Empty for a post from an old site, which nobody can edit';

CREATE TABLE article_topics (
    article_id bigint NOT NULL REFERENCES topics,
    topic_id   bigint NOT NULL REFERENCES topics,
    PRIMARY KEY (article_id, topic_id),
    CHECK (article_id <> topic_id)
);

CREATE INDEX article_topics_topic_id_idx ON article_topics (topic_id);

COMMENT ON TABLE article_topics IS 'Topics of the old forum about the same subject as an article';
