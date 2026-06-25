package model

import "time"

type Purchase struct {
	ID           int64     `json:"id"`
	ItemName     string    `json:"item_name" binding:"required"`
	BuyPrice     float64   `json:"buy_price" binding:"required"`
	Quantity     int       `json:"quantity" binding:"required"`
	BuyDate      time.Time `json:"buy_date"`
	SiteName     string    `json:"site_name" binding:"required"`
	AvgPrice     float64   `json:"avg_price"`
	CurrentPrice *float64  `json:"current_price"`
	Currency     string    `json:"currency"`
}
