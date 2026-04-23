package database

import (
	"database/sql"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

type DBStorage struct{ DB *sql.DB }

func NewDBStorage(driverName, dataSourceName, schemaFile string) (*DBStorage, error) {
	DB, err := sql.Open(driverName, dataSourceName)
	if err != nil {
		return nil, err
	}

	// Read schema file
	schema, err := os.ReadFile(schemaFile)
	if err != nil {
		return nil, err
	}

	// Execute schema
	_, err = DB.Exec(string(schema))
	if err != nil {
		return nil, err
	}

	return &DBStorage{DB: DB}, nil
}
