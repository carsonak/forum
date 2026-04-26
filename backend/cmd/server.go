package main

import (
	"fmt"
	"log"

	"forum/backend/internal/database"
)

func main() {
	fmt.Println("Initializing database...")
	_, err := database.NewSQLiteStore("sqlite3", "./forum.db", "./database/schema.sql")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	fmt.Println("Database initialized successfully!")
}
