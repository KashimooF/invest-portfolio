package repository

import (
	"context"
	"invest-search/internal/model"
)

type InvestSearch interface {
	Create(ctx context.Context, userId int64, r *model.Purchase) error
	GetUserPurchases(ctx context.Context, userID int64) ([]model.Purchase, error)
	GetById(ctx context.Context, userID int64, purchaseID int64) (*model.Purchase, error)
	UpdateCurrentPrice(ctx context.Context, purchaseID int64, newPrice float64) error
	GetAllActive(ctx context.Context, userID int64) ([]model.Purchase, error)
}
