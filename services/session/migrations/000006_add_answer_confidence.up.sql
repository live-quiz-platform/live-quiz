ALTER TABLE session_answers
    ADD COLUMN confidence TEXT NOT NULL DEFAULT 'NESIGUR',
    ADD CONSTRAINT session_answers_confidence_check
        CHECK (confidence IN ('SIGUR', 'NESIGUR', 'GHICESC'));