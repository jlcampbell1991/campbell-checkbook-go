package db

import (
	"context"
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
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.Date, &t.Memo, &t.Amount, &t.Category, &t.LineItemID, &t.LineItem, &t.LineItemBalance, &t.Reconciled, &t.AccountID, &t.LocationID); err != nil {
			return nil, err
		}
		txs = append(txs, t)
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
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.Date, &t.Memo, &t.Amount, &t.Category, &t.LineItemID, &t.LineItem, &t.LineItemBalance, &t.Reconciled, &t.AccountID, &t.LocationID); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return txs, nil
}
