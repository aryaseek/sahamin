package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sahamin/internal/repository"
	"strings"
)

type StockHandler struct {
	repo *repository.StockRepository
}

func NewStockHandler(repo *repository.StockRepository) *StockHandler {
	return &StockHandler{repo: repo}
}

func (h *StockHandler) GetAllStocks(writer http.ResponseWriter, request *http.Request) {
	stocks, err := h.repo.FindAll(request.Context())
	if err != nil {
		http.Error(writer, "failed to get stocks", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(stocks)
}

func (h *StockHandler) GetStock(writer http.ResponseWriter, request *http.Request) {
	stockCode := strings.ToUpper(strings.TrimSpace(request.PathValue("code")))
	fmt.Println(stockCode)
	stock, err := h.repo.FindOne(request.Context(), stockCode)
	if err != nil {
		http.Error(writer, "failed to get stock", http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(stock)
}
