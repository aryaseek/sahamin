package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sahamin/internal/config"
	"sahamin/internal/database"
	"sahamin/internal/handler"
	"sahamin/internal/repository"
)

func main() {
	mux := http.NewServeMux()
	cfg := config.Load()
	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux.HandleFunc("/", handler.HandleHome)

	stockRepo := repository.NewStockRepository(db)
	stockHandler := handler.NewStockHandler(stockRepo)

	mux.HandleFunc("GET /api/stocks", stockHandler.GetAllStocks)

	fmt.Println("Server running at", cfg.Port)
	serverErr := http.ListenAndServe(":"+cfg.Port, mux)
	if serverErr != nil {
		log.Fatal("server failed")
	}
}
