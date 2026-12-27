ALTER TABLE sessions
    ALTER COLUMN join_code DROP NOT NULL,
    ADD COLUMN scheduled_at TIMESTAMPTZ,
    ADD COLUMN course_id TEXT;

DROP INDEX IF EXISTS sessions_join_code_open_uq;

CREATE UNIQUE INDEX sessions_join_code_open_uq
    ON sessions (join_code)
    WHERE join_code IS NOT NULL AND state <> 'finished';
