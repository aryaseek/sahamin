package repository

import (
	"context"
	"sahamin/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StockRepository struct {
	db *pgxpool.Pool
}

func NewStockRepository(db *pgxpool.Pool) *StockRepository {
	return &StockRepository{db: db}
}

func (repo *StockRepository) FindAll(ctx context.Context) ([]model.Stock, error) {
	rows, err := repo.db.Query(ctx,
		`SELECT code, name, sector, has_prices FROM stocks ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stocks []model.Stock
	for rows.Next() {
		var stock model.Stock
		if err := rows.Scan(&stock.Code, &stock.Name, &stock.Sector, &stock.HasPrices); err != nil {
			return nil, err
		}
		stocks = append(stocks, stock)
	}
	return stocks, rows.Err()
}

func (repo *StockRepository) FindOne(ctx context.Context, code string) (*model.Stock, error) {
	var stock model.Stock
	err := repo.db.QueryRow(ctx, `SELECT * FROM stocks WHERE code = $1`, code).
		Scan(&stock.Code, &stock.Name, &stock.Sector, &stock.HasPrices)
	if err != nil {
		return nil, err
	}
	return &stock, nil
}
