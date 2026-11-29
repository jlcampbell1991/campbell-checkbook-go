package db

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// Create inserts a new transaction and returns its generated ID.
func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	id := uuid.New().String()
	now := time.Now().Format(time.RFC3339)
	_, err := r.Pool.Exec(ctx, `INSERT INTO checkbook_transactions 
        (memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id, created_at, updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		tx.Memo,
		tx.Amount,
		tx.Date.Format(time.RFC3339),
		tx.Category,
		tx.Reconciled,
		tx.LineItem,
		tx.LineItemBalance,
		tx.LineItemID,
		tx.AccountID,
		tx.LocationID,
		id,
		now,
		now,
	)
	if err != nil {
		return "", err
	}
	return id, nil
}

// Show retrieves a transaction by ID.
func (r *TransactionRepository) Show(ctx context.Context, id string) (domain.Transaction, error) {
	var (
		t          domain.Transaction
		dateStr    string
		reconciled bool
	)
	row := r.Pool.QueryRow(ctx, `SELECT memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, id FROM checkbook_transactions WHERE id=$1`, id)
	if err := row.Scan(&t.Memo, &t.Amount, &dateStr, &t.Category, &reconciled, &t.LineItem, &t.LineItemBalance, &t.LineItemID, &t.AccountID, &t.LocationID, &t.ID); err != nil {
		return domain.Transaction{}, err
	}
	dt, err := parseDate(dateStr)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("parse date %q: %w", dateStr, err)
	}
	t.Date = dt
	t.Reconciled = reconciled
	return t, nil
}

// Update modifies an existing transaction.
func (r *TransactionRepository) Update(ctx context.Context, tx domain.Transaction) error {
	now := time.Now().Format(time.RFC3339)
	_, err := r.Pool.Exec(ctx, `UPDATE checkbook_transactions SET 
        memo=$1, amount=$2, date=$3, category=$4, reconciled=$5, line_item=$6, line_item_balance=$7, line_item_id=$8, account_id=$9, location_id=$10, updated_at=$11 
        WHERE id=$12`,
		tx.Memo,
		tx.Amount,
		tx.Date.Format(time.RFC3339),
		tx.Category,
		tx.Reconciled,
		tx.LineItem,
		tx.LineItemBalance,
		tx.LineItemID,
		tx.AccountID,
		tx.LocationID,
		now,
		tx.ID,
	)
	return err
}

// Delete removes a transaction by ID.
func (r *TransactionRepository) Delete(ctx context.Context, id string) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM checkbook_transactions WHERE id=$1`, id)
	return err
}
