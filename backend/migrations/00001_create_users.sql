-- +goose Up
-- IF NOT EXISTS so databases created earlier by AutoMigrate are adopted as-is.
CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT,
    email      TEXT NOT NULL,
    dob        TEXT,
    created_at DATETIME,
    updated_at DATETIME,
    is_active  NUMERIC DEFAULT true
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);

-- +goose Down
DROP TABLE users;
