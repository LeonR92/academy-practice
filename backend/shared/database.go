package shared

import (
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Open opens a SQLite database with foreign keys enforced (SQLite has them
// off by default, per connection, so they go in the DSN). TranslateError maps
// driver errors to gorm errors such as gorm.ErrDuplicatedKey.
func Open(dsn string) (*gorm.DB, error) {
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	return gorm.Open(sqlite.Open(dsn+separator+"_foreign_keys=on"), &gorm.Config{TranslateError: true})
}

func Connect() (*gorm.DB, error) {
	return Open("academy.db")
}
