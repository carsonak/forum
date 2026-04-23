package database

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"os"
)

var DB *sql.DB

func InitDB() error {
	var err error
	DB, err = sql.Open("sqlite3", "./forum.db")
	if err != nil {
		return err
	}

	// Read schema file
	schema, err := os.ReadFile("database/schema.sql")
	if err != nil {
		return err
	}

	// Execute schema
	_, err = DB.Exec(string(schema))
	if err != nil {
		return err
	}

	return nil
}
