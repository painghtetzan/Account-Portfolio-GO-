package portfolio

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) GetRealByUserID(ctx context.Context, userID string, accountID string) ([]Position, error) {
	return r.listByUserIDAndType(ctx, userID, "real", accountID)
}

func (r *Repo) GetDemoByUserID(ctx context.Context, userID string, accountID string) ([]Position, error) {
	return r.listByUserIDAndType(ctx, userID, "demo", accountID)
}

func (r *Repo) listByUserIDAndType(ctx context.Context, userID string, accountType string, accountID string) ([]Position, error) {
	query := `
		SELECT
			p.id::text,
			p.account_id::text,
			p.symbol,
			p.quantity::text,
			p.avg_cost_minor,
			p.updated_at
		FROM positions p
		INNER JOIN accounts a ON a.id = p.account_id
		WHERE a.user_id::text = $1
		  AND a.account_type = $2
	`
	args := []any{userID, accountType}

	if trimmedAccountID := strings.TrimSpace(accountID); trimmedAccountID != "" {
		query += ` AND p.account_id::text = $3`
		args = append(args, trimmedAccountID)
	}

	query += ` ORDER BY p.symbol ASC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query %s positions: %w", accountType, err)
	}
	defer rows.Close()

	out := make([]Position, 0)
	for rows.Next() {
		var pos Position
		if err := rows.Scan(
			&pos.ID,
			&pos.AccountID,
			&pos.Symbol,
			&pos.Quantity,
			&pos.AvgCostMinor,
			&pos.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan %s position: %w", accountType, err)
		}
		out = append(out, pos)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %s positions: %w", accountType, err)
	}

	return out, nil
}
