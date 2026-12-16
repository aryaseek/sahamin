package main

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"sahamin/internal/config"
	"sahamin/internal/database"
	"time"
)

type Price struct {
	StockCode string
	Date      time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    int
}

type Profile struct {
	StockCode  string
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
		prices = append(prices, Price{StockCode: p.StockCode, Date: date, Open: open, High: high, Low: low, Close: close, Volume: volume})
	}
	return prices
}

func randRange(rng *rand.Rand, min, max float64) float64 {
	return min + rng.Float64()*(max-min)
}

func randLogRange(rng *rand.Rand, min, max float64) float64 {
	return math.Exp(randRange(rng, math.Log(min), math.Log(max)))
}

func newProfile(code string) Profile {
	hash := fnv.New64a()
	hash.Write([]byte(code))
	seed := hash.Sum64()

	ranges := rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15))

	profile := Profile{
		StockCode:  code,
		StartPrice: math.Round(randLogRange(ranges, 50, 10000)),
		Volatility: randRange(ranges, 0.01, 0.04),
		Drift:      randRange(ranges, -0.0003, 0.0006),
		BaseVolume: int(randLogRange(ranges, 100_000, 50_000_000)),
	}
	return profile
}

type Stock struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Sector    string `json:"sector"`
	HasPrices bool   `json:"has_prices"`
}

func loadStocks() []Stock {
	raw, err := os.ReadFile("cmd/seed/stocks.json")
	if err != nil {
		log.Fatal(err)
	}

	var list []Stock
	if err := json.Unmarshal(raw, &list); err != nil {
		log.Fatal(err)
	}

	return list
}

func main() {

	ctx := context.Background()
	cfg := config.Load()
	db, err := database.Connect(ctx, cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	stockList := loadStocks()
	startDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, stock := range stockList {
		fmt.Println(stock)
		profile := newProfile(stock.Code)
		prices := generateStockPrice(profile, startDate, 1500)

		_, err := db.Exec(ctx,
			`INSERT INTO stocks (code, name, sector, has_prices)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (code) DO NOTHING`,
			stock.Code, stock.Name, stock.Sector, stock.HasPrices,
		)
		if err != nil {
			log.Fatal(err)
		}

		for _, price := range prices {
			_, err := db.Exec(ctx,
				`INSERT INTO prices (stock_code, trade_date, open, high, low, close, volume)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				price.StockCode, price.Date, price.Open, price.High, price.Low, price.Close, price.Volume,
			)
			if err != nil {
				log.Fatal(err)
			}
		}

		_, err = db.Exec(ctx,
			`UPDATE stocks SET has_prices = true WHERE code = $1`,
			stock.Code,
		)
		if err != nil {
			log.Fatal(err)
		}
	}

}
