package pricefetcher

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type RealPriceFetcher struct {
	httpClient *http.Client
	baseURL    string
}

func NewRealPriceFetcher() *RealPriceFetcher {
	return &RealPriceFetcher{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.lis-skins.com/v1",
	}
}



type SearchResponse struct {
	Status string         `json:"status"`
	Data   []SearchResult `json:"data"`
}

type SearchResult struct {
	MarketHashName string  `json:"market_hash_name"`
	Price          float64 `json:"price"`
	Currency       string  `json:"currency"`
}

func (r *RealPriceFetcher) GetCurrentPrice(ctx context.Context, itemName string) (float64, error) {

	escapedName := url.QueryEscape(itemName)

	fullURL := fmt.Sprintf("%s/market/search?name=%s", r.baseURL, escapedName)

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return 0, fmt.Errorf("ошибка создания запроса: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("ошибка HTTP запроса: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API вернул статус %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	var searchResp SearchResponse
	if err := json.Unmarshal(body, &searchResp); err != nil {
		return 0, fmt.Errorf("ошибка парсинга JSON: %w", err)
	}

	if searchResp.Status != "success" {
		return 0, fmt.Errorf("API вернул статус error")
	}

	if len(searchResp.Data) == 0 {
		return 0, fmt.Errorf("предмет '%s' не найден", itemName)
	}

	return searchResp.Data[0].Price, nil
}
