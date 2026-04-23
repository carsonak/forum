package main

import (
	"fmt"
	"forum-backend/database"
	"log"
)

func main() {
	fmt.Println("Initializing database...")
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	fmt.Println("Database initialized successfully!")
}
