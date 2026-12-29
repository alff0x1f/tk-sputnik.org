ALTER TABLE users ADD COLUMN avatar text;

COMMENT ON COLUMN users.avatar IS 'Name of the file in the directory of avatars. Empty for a user without an image, the pages show the initials';
