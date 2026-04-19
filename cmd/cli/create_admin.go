package main

import (
	"bus-tracker/internal/config"
	"bus-tracker/internal/db"
	"bus-tracker/internal/repository"
	"bus-tracker/internal/service"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		log.Println("Usage: go run cmd/cli/create_admin.go <username> <password>")
		return
	}
	username := os.Args[1]
	password := os.Args[2]

	cfg := config.LoadConfig()
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)
	db.InitDB(connStr)

	hash, err := service.HashPassword(password)
	if err != nil {
		log.Fatal("Error hashing password:", err)
	}

	err = repository.CreateUser(username, hash, "admin")
	if err != nil {
		log.Fatal("Error creating user:", err)
	}

	log.Printf("Successfully created or updated admin user '%s'\n", username)
}
