package main

import (
	"context"
	_ "embed"
	"log"
	"os"
	"sahamin/internal/config"
	"sahamin/internal/database"
)

func main() {
	sqlBytes, err := os.ReadFile("cmd/migrate/schema.sql")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	cfg := config.Load()
	db, err := database.Connect(ctx, cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(ctx, string(sqlBytes)); err != nil {
		log.Fatalf("migrate gagal: %v", err)
	}
	log.Println("migrate selesai")
}
