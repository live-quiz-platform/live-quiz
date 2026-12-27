ALTER TABLE session_answers
    DROP CONSTRAINT IF EXISTS session_answers_answer_time_check,
    DROP COLUMN IF EXISTS answer_time_ms;