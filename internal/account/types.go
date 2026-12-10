package account

import "time"

type CashBalance struct {
	Currency     string `json:"currency"`
	BalanceMinor int64  `json:"balance_minor"`
}

type Account struct {
	ID           string        `json:"id"`
	UserID       string        `json:"user_id"`
	AccountType  string        `json:"account_type"` // "demo" or "real"
	CreatedAt    time.Time     `json:"created_at"`
	CashBalances []CashBalance `json:"cash_balances"`
}