// Package migrations embeds the goose SQL migrations and applies them.
// Create a new one with:
//
//	goose -dir migrations create <name> sql
package migrations

import (
	"context"
	"database/sql"
	"embed"

	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var files embed.FS

// Up applies all pending migrations to a SQLite database.
func Up(db *sql.DB) error {
	p, err := goose.NewProvider(goose.DialectSQLite3, db, files)
	if err != nil {
		return err
	}
	_, err = p.Up(context.Background())
	return err
}
