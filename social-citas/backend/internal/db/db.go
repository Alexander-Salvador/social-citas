package db

import (
	"database/sql"
	"embed"
	"io/fs"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schemaFS embed.FS

var DB *sql.DB

// Init opens a SQLite database with WAL mode and runs schema.sql.
func Init(dbPath string) error {
	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	if err = DB.Ping(); err != nil {
		return err
	}

	schema, err := fs.ReadFile(schemaFS, "schema.sql")
	if err != nil {
		return err
	}

	if _, err := DB.Exec(string(schema)); err != nil {
		return err
	}

	log.Println("Database initialized with WAL mode")
	return nil
}

// Close closes the database connection.
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
