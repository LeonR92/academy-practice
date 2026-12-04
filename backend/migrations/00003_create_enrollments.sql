-- +goose Up
CREATE TABLE enrollments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users (id),
    course_id  INTEGER NOT NULL REFERENCES courses (id),
    created_at DATETIME,
    UNIQUE (user_id, course_id)
);
CREATE INDEX idx_enrollments_course_id ON enrollments (course_id);

-- +goose Down
DROP TABLE enrollments;
