package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"invest-search/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

const purchaseFields = "id, item_name, price, quantity, avg_price, site_name, created_at, current_price, currency"

type Repo struct {
	db *pgxpool.Pool
}

func NewPosgresRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{db: pool}
}

func (r *Repo) Create(ctx context.Context, userID int64, p *model.Purchase) error {

	query := `
			INSERT INTO user_items(user_id, item_name, site_name, price, quantity,avg_price, currency)
			VALUES($1, $2, $3, $4, $5, $6, $7)
			RETURNING id;`

	var ret int64

	avgPrice := p.BuyPrice

	err := r.db.QueryRow(ctx, query,
		userID,
		p.ItemName,
		p.SiteName,
		p.BuyPrice,
		p.Quantity,
		avgPrice,
		p.Currency,
	).Scan(&ret)

	if err != nil {
		return err
	}
	p.ID = ret
	return nil

}

func (r *Repo) GetUserPurchases(ctx context.Context, userID int64) ([]model.Purchase, error) {

	query := `SELECT ` + purchaseFields + ` FROM user_items WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	purchase := make([]model.Purchase, 0)

	for rows.Next() {

		var p model.Purchase

		err := rows.Scan(

			&p.ID,
			&p.ItemName,
			&p.BuyPrice,
			&p.Quantity,
			&p.AvgPrice,
			&p.SiteName,
			&p.BuyDate,
			&p.CurrentPrice,
			&p.Currency,
		)
		if err != nil {
			return nil, err
		}
		purchase = append(purchase, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return purchase, err
}

func (r *Repo) GetById(ctx context.Context, userID int64, purchaseID int64) (*model.Purchase, error) {

	query := `SELECT ` + purchaseFields + ` FROM user_items WHERE user_id = $1 AND id = $2`

	var p model.Purchase

	err := r.db.QueryRow(ctx, query, userID, purchaseID).Scan(
		&p.ID,
		&p.ItemName,
		&p.BuyPrice,
		&p.Quantity,
		&p.AvgPrice,
		&p.SiteName,
		&p.BuyDate,
		&p.CurrentPrice,
		&p.Currency,
	)

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("purchase not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get purchase: %w", err)
	}

	return &p, nil
}
func (r *Repo) UpdateCurrentPrice(ctx context.Context, purchaseID int64, newPrice float64) error {

	query := `UPDATE user_items SET current_price = $1 WHERE id = $2`

	_, err := r.db.Exec(ctx, query, newPrice, purchaseID)

	if err != nil {
		return fmt.Errorf("failed to update current price: %w", err)
	}
	return nil

}

func (r *Repo) GetAllActive(ctx context.Context, userID int64) ([]model.Purchase, error) {

	query := `SELECT id, item_name, current_price 
	FROM user_items 
	WHERE  user_id = $1 ANd 
	status = 'in_inventory'`

	rows, err := r.db.Query(ctx, query, userID)

	if err != nil {
		return nil, err
	}
	purchase := make([]model.Purchase, 0)
	defer rows.Close()

	for rows.Next() {
		var p model.Purchase

		err := rows.Scan(
			&p.ID,
			&p.ItemName,
			&p.CurrentPrice)

		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		purchase = append(purchase, p)

	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %w", err)
	}
	return purchase, nil

}
