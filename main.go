package main

import (
	"fmt"
	"log"
	"net/http"
	"sahamin/internal/config"
	"sahamin/internal/handlers"
)

func main() {
	mux := http.NewServeMux()
	cfg := config.Load()

	mux.HandleFunc("/", handlers.HandleHome)

	fmt.Println("Server running at", cfg.Port)
	err := http.ListenAndServe(":"+cfg.Port, mux)
	if err != nil {
		log.Fatal("server failed")
	}
}
