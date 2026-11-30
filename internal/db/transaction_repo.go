package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type TransactionRepository struct {
	Pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{Pool: pool}
}

// Index returns a slice of transactions for the given page.
// Pagination uses a fixed page size of 100 rows. Page 0 returns the first 100 rows.
func (r *TransactionRepository) Index(page int) ([]domain.Transaction, error) {
// Existing implementation unchanged
	const query = `
    SELECT id, date, memo, amount, category, line_item_id, line_item,
           line_item_balance, reconciled, account_id, location_id
      FROM checkbook_transactions
     ORDER BY reconciled, date DESC
     LIMIT 100 OFFSET $1`

	offset := page * 100
	rows, err := r.Pool.Query(context.Background(), query, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		var dateStr string
		if err := rows.Scan(
			&tx.ID,
			&dateStr,
			&tx.Memo,
			&tx.Amount,
			&tx.Category,
			&tx.LineItemID,
			&tx.LineItem,
			&tx.LineItemBalance,
			&tx.Reconciled,
			&tx.AccountID,
			&tx.LocationID,
		); err != nil {
			return nil, err
		}
		if dateStr != "" {
			// Try RFC3339 first (e.g., "2026-11-29T00:00:00Z"), then fallback to simple date format.
			if parsed, err := time.Parse(time.RFC3339, dateStr); err == nil {
				tx.Date = parsed
			} else if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
				tx.Date = parsed
			} else {
				return nil, fmt.Errorf("failed to parse transaction date %q: %w", dateStr, err)
			}
		}
		txs = append(txs, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return txs, nil
}

// GetAll returns all transactions for CSV download (stub).
func (r *TransactionRepository) GetAll() ([]domain.Transaction, error) {
	return []domain.Transaction{}, nil
}

// DeleteTransaction removes a transaction by ID, ensuring it belongs to the given line item.
func (r *TransactionRepository) DeleteTransaction(ctx context.Context, lineItemID, txID string) error {
	const query = `DELETE FROM checkbook_transactions WHERE id = $1 AND line_item_id = $2`
	_, err := r.Pool.Exec(ctx, query, txID, lineItemID)
	return err
}

// ToggleReconciled updates the reconciled flag for a transaction to the opposite of the provided value.
func (r *TransactionRepository) ToggleReconciled(id string, reconciled bool) error {
	// Set to the opposite value.
	newVal := !reconciled
	const query = `UPDATE checkbook_transactions SET reconciled = $1 WHERE id = $2`
	_, err := r.Pool.Exec(context.Background(), query, newVal, id)
	return err
}
