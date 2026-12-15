package model

import "time"

type Price struct {
	StockCode string
	Date      time.Time
	Open      int
	High      int
	Low       int
	Close     int
	Volume    float64
}

type PriceQuery struct {
	Code  string
	Start time.Time
	End   time.Time
	// Interval string
}
