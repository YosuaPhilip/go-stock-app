package repositories

import (
	"context"
	"go-stock-app/db"
	"go-stock-app/models"
	"time"
)

func GetAllStocks(ctx context.Context) ([]models.Stock, error) {
	rows, err := db.DB.Query(ctx, `SELECT id, name, quantity, price, updated_at FROM stock`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stocks []models.Stock

	for rows.Next() {
		var s models.Stock
		err := rows.Scan(&s.ID, &s.Name, &s.Quantity, &s.Price, &s.UpdatedAt)
		if err != nil {
			return nil, err

		}

		stocks = append(stocks, s)
	}

	return stocks, nil

}

func InsertStock(ctx context.Context, s *models.Stock) error {
	query := `INSERT INTO stock (name, quantity, price, updated_at) VALUES ($1, $2, $3, $4) RETURNING id`

	err := db.DB.QueryRow(ctx, query, s.Name, s.Quantity, s.Price, time.Now()).Scan(&s.ID)

	return err
}

func UpdateStock(ctx context.Context, s *models.Stock) error {
	query := `UPDATE stock SET name = $1, quantity = $2, price = $3, updated_at = $4 WHERE id = $5 RETURNING id, name, quantity, price, update_at`

	err := db.DB.QueryRow(ctx, query, s.Name, s.Quantity, s.Price, time.Now(), s.ID).Scan(&s.ID, &s.Name, &s.Quantity, &s.Price, &s.UpdatedAt)

	return err
}

func GetStockById(ctx context.Context, id int) (*models.Stock, error) {
	query := `SELECT id, name, quantity, price, updated_at FROM stock WHERE id = $1`

	var s models.Stock

	err := db.DB.QueryRow(ctx, query, id).Scan(&s.ID, &s.Name, &s.Quantity, &s.Price, &s.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &s, nil

}

func DeleteStock(ctx context.Context, id int) error {
	query := `DELETE FROM stock WHERE id = $1`
	_, err := db.DB.Exec(ctx, query, id)
	return err
}
