ALTER TABLE session_answers
    DROP CONSTRAINT IF EXISTS session_answers_confidence_check,
    DROP COLUMN IF EXISTS confidence;