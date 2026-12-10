package portfolio

import "time"

type Position struct {
	ID           string    `json:"id"`
	AccountID    string    `json:"account_id"`
	Symbol       string    `json:"symbol"`
	Quantity     string    `json:"quantity"`
	AvgCostMinor int64     `json:"avg_cost_minor"`
	UpdatedAt    time.Time `json:"updated_at"`
}