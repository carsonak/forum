package main

import (
	"fmt"
	"forum/backend/internal/database"
	"log"
)

func main() {
	fmt.Println("Initializing database...")
	_, err := database.NewDBStorage("sqlite3", "./forum.db", "./database/schema.sql")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	fmt.Println("Database initialized successfully!")
}
