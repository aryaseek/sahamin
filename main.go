package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sahamin/internal/cache"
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

	rdb, err := cache.Connect(ctx, cfg.RedisAddress, cfg.RedisPass)
	if err != nil {
		log.Fatal(err)
	}
	defer rdb.Close()

	stockRepo := repository.NewStockRepository(db)
	priceRepo := repository.NewPriceRepository(db)
	stockHandler := handler.NewStockHandler(stockRepo)
	priceHandler := handler.NewPriceHandler(priceRepo)

	mux.HandleFunc("/", handler.HandleHome)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	mux.HandleFunc("GET /api/stocks", stockHandler.GetAllStocks)
	mux.HandleFunc("GET /api/stocks/{code}", stockHandler.GetStock)
	mux.HandleFunc("GET /api/stocks/{code}/prices", priceHandler.GetPricesByStock)

	fmt.Println("Server running at", cfg.Port)
	serverErr := http.ListenAndServe(":"+cfg.Port, mux)
	if serverErr != nil {
		log.Fatal("server failed")
	}
}
