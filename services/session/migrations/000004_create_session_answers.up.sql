CREATE TABLE session_answers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    question_position INTEGER NOT NULL,
    user_id TEXT NOT NULL,
    option_ids TEXT[] NOT NULL,
    score DOUBLE PRECISION NOT NULL DEFAULT 0,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
