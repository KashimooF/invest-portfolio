package pricefetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var (
	allItems   []SkinportItem
	lastUpdate time.Time

	cacheTimeout = 5 * time.Minute
)

func getAllItems(ctx context.Context) ([]SkinportItem, error) {

	if time.Since(lastUpdate) < cacheTimeout && allItems != nil {

		return allItems, nil
	}

	url := "https://api.skinport.com/v1/items?app_id=730&currency=USD"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)

	if err != nil {

		return nil, fmt.Errorf("Ошибка создания запроса: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)

	if err != nil {

		return nil, fmt.Errorf("Ошибка запроса к Skinport :%w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {

		return nil, fmt.Errorf("Skinport API вернул статус %d", resp.StatusCode)
	}

	var items []SkinportItem

	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {

		return nil, fmt.Errorf("ошибка парсинага JSON %w", err)
	}

	allItems = items

	return items, nil
}

func SearchItems(ctx context.Context, query string) ([]SkinportItem, error) {

	allItems, err := getAllItems(ctx)

	if err != nil {
		return nil, err
	}

	if len(query) < 2 {
		return []SkinportItem{}, nil
	}

	var results []SkinportItem

	lowerQuery := strings.ToLower(query)

	for _, items := range allItems {

		if strings.Contains(strings.ToLower(items.MarketHashName), lowerQuery) {

			results = append(results, items)
		}
		if len(results) >= 20 {
			break
		}
	}

	return results, nil
}
