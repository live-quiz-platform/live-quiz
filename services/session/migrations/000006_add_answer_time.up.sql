ALTER TABLE session_answers
    ADD COLUMN answer_time_ms BIGINT NOT NULL DEFAULT 0,
    ADD CONSTRAINT session_answers_answer_time_check CHECK (answer_time_ms >= 0);