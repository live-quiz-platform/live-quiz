CREATE TABLE courses (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    enrollment_code TEXT NOT NULL UNIQUE,
    professor_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX courses_name_lower_uq ON courses (LOWER(name));
CREATE INDEX courses_professor_id_idx ON courses (professor_id);

CREATE TABLE groups (
    id UUID PRIMARY KEY,
    course_id UUID NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX groups_course_id_name_lower_uq ON groups (course_id, LOWER(name));
CREATE INDEX groups_course_id_idx ON groups (course_id);
