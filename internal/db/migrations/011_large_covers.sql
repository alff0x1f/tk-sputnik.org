ALTER TABLE topics ADD COLUMN cover_large text;

COMMENT ON COLUMN topics.cover_large IS 'Name of the large image in the directory of article files. Empty if the image is too narrow for the large block';
