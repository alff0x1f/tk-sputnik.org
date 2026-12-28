ALTER TABLE users
    ADD COLUMN role text NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'admin', 'member')),
    ADD COLUMN visited_on date;

UPDATE users SET role = 'owner' WHERE id = (SELECT min(id) FROM users);

CREATE UNIQUE INDEX users_owner_key ON users (role) WHERE role = 'owner';

COMMENT ON COLUMN users.visited_on IS 'Last day with a visit, in the time zone of the club';
