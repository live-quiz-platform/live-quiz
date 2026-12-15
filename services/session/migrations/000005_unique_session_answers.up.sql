ALTER TABLE session_answers
    ADD CONSTRAINT session_answers_session_question_user_key
    UNIQUE (session_id, question_position, user_id);
