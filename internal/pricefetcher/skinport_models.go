package pricefetcher

type SkinportItem struct {
	MarketHashName string  `json:"market_hash_name"`
	SuggestedPrice float64 `json:"suggested_price"`
	MinPrice       float64 `json:"min_price"`
	MaxPrice       float64 `json:"max_price"`
	Currency       float64 `json:"currency"`
}
