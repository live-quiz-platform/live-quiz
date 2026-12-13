CREATE TABLE enrollments (
    course_id UUID NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    student_id UUID NOT NULL,
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT enrollments_pkey PRIMARY KEY (course_id, student_id)
);

CREATE INDEX enrollments_student_id_idx ON enrollments (student_id);
