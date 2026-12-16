package model

type Stock struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Sector    string `json:"sector"`
	HasPrices bool   `json:"has_prices"`
}
