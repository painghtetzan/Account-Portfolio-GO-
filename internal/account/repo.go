package account

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) GetRealByUserID(ctx context.Context, userID string) (*Account, error) {
	return r.getByUserIDAndType(ctx, userID, "real")
}

func (r *Repo) GetDemoByUserID(ctx context.Context, userID string) (*Account, error) {
	return r.getByUserIDAndType(ctx, userID, "demo")
}

func (r *Repo) getByUserIDAndType(ctx context.Context, userID, accountTypeFilter string) (*Account, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			a.id::text,
			a.user_id::text,
			a.account_type,
			a.created_at,
			COALESCE(cb.currency, ''),
			COALESCE(cb.balance_minor, 0)
		FROM accounts a
		LEFT JOIN cash_balances cb ON cb.account_id = a.id
		WHERE a.user_id::text = $1
		  AND a.account_type = $2
		ORDER BY a.created_at ASC, cb.currency ASC
	`, userID, accountTypeFilter)
	if err != nil {
		return nil, fmt.Errorf("query %s account: %w", accountTypeFilter, err)
	}
	defer rows.Close()

	var acc *Account

	for rows.Next() {
		var (
			accID       string
			accUserID   string
			accountType string
			createdAt   time.Time
			currency    string
			balMinor    int64
		)

		if err := rows.Scan(&accID, &accUserID, &accountType, &createdAt, &currency, &balMinor); err != nil {
			return nil, fmt.Errorf("scan %s account row: %w", accountTypeFilter, err)
		}

		if acc == nil {
			acc = &Account{
				ID:           accID,
				UserID:       accUserID,
				AccountType:  accountType,
				CreatedAt:    createdAt,
				CashBalances: []CashBalance{},
			}
		}

		if currency != "" {
			acc.CashBalances = append(acc.CashBalances, CashBalance{
				Currency:     currency,
				BalanceMinor: balMinor,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %s account rows: %w", accountTypeFilter, err)
	}

	return acc, nil
}
