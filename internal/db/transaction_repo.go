package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type TransactionRepository struct {
    Pool *pgxpool.Pool
}
	Pool *pgxpool.Pool
}

func parseDate(s string) (time.Time, error) {
	// Try ISO‑8601 / RFC3339 first.
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	// Fallback to simple date layout used by the Scala reference.
	const layout = "2006-01-02"
	return time.Parse(layout, s)
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{Pool: pool}
}

// Index returns a slice of transactions for the given page.
func (r *TransactionRepository) Index(page int) ([]domain.Transaction, error) {
	if page < 0 {
		page = 0
	}
	ctx := context.Background()
	const pageSize = 50
	offset := page * pageSize
	rows, err := r.Pool.Query(ctx, `SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id FROM checkbook_transactions ORDER BY reconciled, date DESC LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.Transaction
	for rows.Next() {
		var (
			id, dateStr, memo, category, lineItemID, lineItem, accountID, locationID string
			amount, lineItemBalance                                                  float64
			reconciled                                                               bool
		)
		if err := rows.Scan(&id, &dateStr, &memo, &amount, &category, &lineItemID, &lineItem, &lineItemBalance, &reconciled, &accountID, &locationID); err != nil {
			return nil, err
		}
		category = strings.ToLower(category)
		dt, err := parseDate(dateStr)
		if err != nil {
			return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
		}
		txs = append(txs, domain.Transaction{ID: id, Date: dt, Memo: memo, Amount: amount, Category: category, LineItemID: lineItemID, LineItem: lineItem, LineItemBalance: lineItemBalance, Reconciled: reconciled, AccountID: accountID, LocationID: locationID})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return txs, nil
}

// GetAll returns all transactions for CSV download.
func (r *TransactionRepository) GetAll() ([]domain.Transaction, error) {
	ctx := context.Background()
	rows, err := r.Pool.Query(ctx, `SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id FROM checkbook_transactions ORDER BY date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.Transaction
	for rows.Next() {
		var (
			id, dateStr, memo, category, lineItemID, lineItem, accountID, locationID string
			amount, lineItemBalance                                                  float64
			reconciled                                                               bool
		)
		if err := rows.Scan(&id, &dateStr, &memo, &amount, &category, &lineItemID, &lineItem, &lineItemBalance, &reconciled, &accountID, &locationID); err != nil {
			return nil, err
		}
		category = strings.ToLower(category)
		dt, err := parseDate(dateStr)
		if err != nil {
			return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
		}
		txs = append(txs, domain.Transaction{ID: id, Date: dt, Memo: memo, Amount: amount, Category: category, LineItemID: lineItemID, LineItem: lineItem, LineItemBalance: lineItemBalance, Reconciled: reconciled, AccountID: accountID, LocationID: locationID})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return txs, nil
}
