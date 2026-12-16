package model

import "time"

type Price struct {
	StockCode string    `json:"stock_code"`
	Date      time.Time `json:"date"`
	Open      int       `json:"open"`
	High      int       `json:"high"`
	Low       int       `json:"low"`
	Close     int       `json:"close"`
	Volume    float64   `json:"volume"`
}

type PriceQuery struct {
	Code  string    `json:"code"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	// Interval string
}
