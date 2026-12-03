package shared

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Open opens a SQLite database. TranslateError maps driver errors
// to gorm errors such as gorm.ErrDuplicatedKey.
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(dsn), &gorm.Config{TranslateError: true})
}

func Connect() (*gorm.DB, error) {
	return Open("academy.db")
}
