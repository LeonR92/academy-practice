-- +goose Up
CREATE TABLE course_types (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    description TEXT NOT NULL
);

CREATE TABLE courses (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    name           TEXT NOT NULL,
    course_type_id INTEGER NOT NULL REFERENCES course_types (id),
    created_at     DATETIME,
    updated_at     DATETIME
);
CREATE INDEX idx_courses_course_type_id ON courses (course_type_id);

-- +goose Down
DROP TABLE courses;
DROP TABLE course_types;
