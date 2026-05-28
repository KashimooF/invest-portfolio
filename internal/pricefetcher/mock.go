package pricefetcher

import (
	"context"
	"strings"
)

type MockePriceFetcher struct {
}

func (m *MockePriceFetcher) GetCurrentPrice(ctx context.Context, itemName string) (float64, error) {

	if strings.Contains(itemName, "AK-47") {
		return 250.00, nil
	}
	if strings.Contains(itemName, "AWP") {
		return 1000.00, nil
	}

	return 00.00, nil

}
