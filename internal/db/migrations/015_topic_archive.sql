ALTER TABLE topics
    ADD COLUMN archived_at timestamptz,
    ADD COLUMN deleted_at timestamptz,
    ADD COLUMN deleted_by bigint REFERENCES users ON UPDATE CASCADE,
    ADD CONSTRAINT topics_deletion_check CHECK ((deleted_at IS NULL) = (deleted_by IS NULL));

COMMENT ON COLUMN topics.archived_at IS 'An archived topic is not in the usual lists. It keeps its pin and its closed comments for the return from the archive';
COMMENT ON COLUMN topics.deleted_at IS 'Only admins see a deleted topic. It keeps all its data, so they can restore it';
