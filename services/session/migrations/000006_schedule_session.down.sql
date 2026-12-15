DROP INDEX IF EXISTS sessions_join_code_open_uq;

CREATE UNIQUE INDEX sessions_join_code_open_uq
    ON sessions (join_code)
    WHERE state <> 'finished';

ALTER TABLE sessions
    DROP COLUMN IF EXISTS course_id,
    DROP COLUMN IF EXISTS scheduled_at;

UPDATE sessions SET join_code = '' WHERE join_code IS NULL;

ALTER TABLE sessions
    ALTER COLUMN join_code SET NOT NULL;
