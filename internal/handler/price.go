package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sahamin/internal/model"
	"sahamin/internal/repository"
	"strings"
	"time"
)

type PriceHandler struct {
	repo *repository.PriceRepository
}

func NewPriceHandler(repo *repository.PriceRepository) *PriceHandler {
	return &PriceHandler{repo: repo}
}

func (h *PriceHandler) GetPricesByStock(writer http.ResponseWriter, request *http.Request) {
	params := request.URL.Query()
	stockCode := strings.ToUpper(strings.TrimSpace(request.PathValue("code")))

	endParams := params.Get("end")
	if endParams == "" {
		endParams = time.Now().Format("2006-01-02")
	}
	startParams := params.Get("start")
	if startParams == "" {
		startParams = time.Now().AddDate(0, -3, 0).Format("2006-01-02")
	}

	start, err := time.Parse("2006-01-02", startParams)
	if err != nil {
		http.Error(writer, "format start harus YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	end, err := time.Parse("2006-01-02", endParams)
	if err != nil {
		http.Error(writer, "format start harus YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	query := model.PriceQuery{Code: stockCode, Start: start, End: end}
	fmt.Println(query)
	prices, err := h.repo.FindAllWithStockCode(request.Context(), query)
	if err != nil {
		http.Error(writer, "failed to get prices", http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	json.NewEncoder(writer).Encode(prices)
}
