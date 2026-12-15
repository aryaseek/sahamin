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
	priceRepo := repository.NewPriceRepository(db)
	stockHandler := handler.NewStockHandler(stockRepo)
	priceHandler := handler.NewPriceHandler(priceRepo)

	mux.HandleFunc("GET /api/stocks", stockHandler.GetAllStocks)
	mux.HandleFunc("GET /api/stocks/{code}", stockHandler.GetStock)
	mux.HandleFunc("GET /api/stocks/{code}/prices", priceHandler.GetPricesByStock)

	fmt.Println("Server running at", cfg.Port)
	serverErr := http.ListenAndServe(":"+cfg.Port, mux)
	if serverErr != nil {
		log.Fatal("server failed")
	}
}
