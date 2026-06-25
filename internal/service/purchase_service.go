package service

import (
	"context"
	"errors"
	"fmt"
	"invest-search/internal/model"
	"invest-search/internal/pricefetcher"
	"invest-search/internal/repository"
)

type PurchaseService struct {
	repo  repository.InvestSearch
	price pricefetcher.PriceFetcher
}

func NewPurchaseService(repo repository.InvestSearch, price pricefetcher.PriceFetcher) *PurchaseService {
	return &PurchaseService{repo: repo, price: price}
}

func (s *PurchaseService) AddPurchase(ctx context.Context, userID int64, p *model.Purchase) error {

	if p.ItemName == "" {
		return errors.New("item_name is requierd")
	}
	if p.BuyPrice <= 0 {
		return errors.New("buy_price must be positive")
	}
	if p.Quantity <= 0 {
		return errors.New("buy_price must be positive")
	}
	return s.repo.Create(ctx, userID, p)

}

func (s *PurchaseService) GetUserPurchases(ctx context.Context, userID int64) ([]model.Purchase, error) {

	if userID <= 0 {
		return nil, errors.New("некорректный ID пользователя: должен быть больше нуля")
	}

	return s.repo.GetUserPurchases(ctx, userID)
}

func (s *PurchaseService) CalculateProfit(ctx context.Context, userID, purchases int64) (profit float64, cyrrentPrice float64, err error) {

	purc, err := s.repo.GetById(ctx, userID, purchases)

	if err != nil {
		return 0, 0, fmt.Errorf("failed to get purchase: %w", err)
	}

	currPrice, err := s.price.GetCurrentPrice(ctx, purc.ItemName)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get price: %w", err)
	}

	calculatedProfit := (currPrice - purc.BuyPrice) * float64(purc.Quantity)

	return calculatedProfit, currPrice, nil

}

func (s *PurchaseService) GetCachedProfit(ctx context.Context, userID, purchaseID int64) (profit float64, currentPrice float64, err error) {

	purc, err := s.repo.GetById(ctx, userID, purchaseID)

	if err != nil {
		return 0, 0, fmt.Errorf("falied to get purchase: %w", err)
	}

	if purc.CurrentPrice == nil {
		return 0, 0, errors.New("цена ещё не обновлена, попробуйте позже")
	}
	if *purc.CurrentPrice == 0 {
		return 0, 0, errors.New("цена ещё не обновлена, попробуйте позже")

	}

	profit = (*purc.CurrentPrice - purc.BuyPrice) * float64(purc.Quantity)

	return profit, *purc.CurrentPrice, nil
}
