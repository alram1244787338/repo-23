package main

import (
	"fmt"
	"log"
	"os"
	"tax-review/api"
	"tax-review/config"
	"tax-review/db"
	"tax-review/seed"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			runMigrations(cfg)
			return
		case "seed":
			runSeed(cfg)
			return
		case "serve":
			runServer(cfg)
			return
		}
	}

	runServer(cfg)
}

func runMigrations(cfg *config.Config) {
	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.Migrate(database)
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	fmt.Println("Migrations completed successfully")
}

func runSeed(cfg *config.Config) {
	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = seed.Run(database)
	if err != nil {
		log.Fatalf("Failed to run seed: %v", err)
	}

	fmt.Println("Seed data imported successfully")
}

func runServer(cfg *config.Config) {
	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.Migrate(database)
	if err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	server := api.NewServer(cfg, database)
	log.Printf("Server starting on port %s", cfg.ServerPort)
	server.Start()
}