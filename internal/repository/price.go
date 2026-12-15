package repository

import (
	"context"
	"sahamin/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PriceRepository struct {
	db *pgxpool.Pool
}

func NewPriceRepository(db *pgxpool.Pool) *PriceRepository {
	return &PriceRepository{db: db}
}

func (repo *PriceRepository) FindAllWithStockCode(ctx context.Context, query model.PriceQuery) ([]model.Price, error) {
	rows, err := repo.db.Query(ctx,
		`SELECT stock_code, trade_date, open, high, low, close, volume FROM prices WHERE stock_code = $1 AND trade_date BETWEEN $2 AND $3 ORDER BY trade_date`,
		query.Code, query.Start, query.End)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prices []model.Price

	for rows.Next() {
		var price model.Price
		if err := rows.Scan(&price.StockCode, &price.Date, &price.Open, &price.High, &price.Low, &price.Close, &price.Volume); err != nil {
			return nil, err
		}
		prices = append(prices, price)
	}
	return prices, rows.Err()
}
