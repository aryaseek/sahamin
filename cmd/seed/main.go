package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"sahamin/internal/config"
	"sahamin/internal/database"
	"time"
)

type Price struct {
	Date   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int
}

type Profile struct {
	StartPrice float64
	Volatility float64
	Drift      float64
	BaseVolume int
}

func generateStockPrice(p Profile, start time.Time, days int) []Price {
	prices := make([]Price, 0, days)
	prevClose := p.StartPrice
	date := start

	for len(prices) < days {
		date = date.AddDate(0, 0, 1)

		dayName := date.Weekday().String()
		fmt.Println(dayName)
		if dayName == "Saturday" || dayName == "Sunday" {
			continue
		}

		randomFloat := rand.NormFloat64()
		returnPrice := p.Drift + p.Volatility*randomFloat

		close := math.Round(prevClose * (1 + returnPrice))

		gap := 0.003 * rand.NormFloat64()
		open := math.Round(prevClose * (1 + gap))

		high := math.Round(math.Max(open, close) * (1 + 0.005*math.Abs(rand.NormFloat64())))
		low := math.Round(math.Min(open, close) * (1 - 0.005*math.Abs(rand.NormFloat64())))
		faktor := math.Exp(0.4*rand.NormFloat64()) + 10*math.Abs(returnPrice)
		volume := int(float64(p.BaseVolume) * faktor)
		prices = append(prices, Price{Date: date, Open: open, High: high, Low: low, Close: close, Volume: volume})
	}
	return prices
}

func main() {
	profile := Profile{StartPrice: 121, Volatility: 0.30, Drift: 0.0003, BaseVolume: 13000000}
	startDate := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	prices := generateStockPrice(profile, startDate, 30)

	for i := 0; i < len(prices); i++ {
		fmt.Println(prices[i])
	}

	ctx := context.Background()
	cfg := config.Load()
	db, err := database.Connect(ctx, cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
}
