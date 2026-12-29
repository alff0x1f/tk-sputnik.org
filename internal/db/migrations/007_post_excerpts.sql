ALTER TABLE posts ADD COLUMN excerpt text NOT NULL DEFAULT '';

COMMENT ON COLUMN posts.excerpt IS 'Start of the text of the post, without HTML and quotes. It is not escaped. Empty if the post has no text of its own';
