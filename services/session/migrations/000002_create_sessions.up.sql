CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id TEXT NOT NULL,
    source_quiz_id TEXT NOT NULL,
    title TEXT NOT NULL,
    join_code TEXT NOT NULL,
    state TEXT NOT NULL DEFAULT 'lobby',
    time_per_question_seconds INTEGER NOT NULL,
    speed_bonus_enabled BOOLEAN NOT NULL,
    current_question_position INTEGER,
    deadline_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX sessions_join_code_open_uq
    ON sessions (join_code)
    WHERE state <> 'finished';

CREATE TABLE session_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    source_question_id TEXT NOT NULL,
    question_type TEXT NOT NULL,
    text TEXT NOT NULL,
    UNIQUE (session_id, position)
);

CREATE TABLE session_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_question_id UUID NOT NULL REFERENCES session_questions (id) ON DELETE CASCADE,
    source_option_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    text TEXT NOT NULL,
    is_correct BOOLEAN NOT NULL,
    UNIQUE (session_question_id, position),
    UNIQUE (session_question_id, source_option_id)
);
