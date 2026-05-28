package pricefetcher

import "context"

type PriceFetcher interface {
	GetCurrentPrice(ctx context.Context, itemName string) (float64, error)
}
