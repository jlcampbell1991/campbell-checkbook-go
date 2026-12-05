package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type TransactionRepository struct {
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

// Create inserts a new transaction and returns its generated ID.
func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (string, error) {
	id := uuid.New().String()
	now := time.Now().Format(time.RFC3339)
	_, err := r.Pool.Exec(ctx, `INSERT INTO checkbook_transactions 
        (memo, amount, date, category, reconciled, line_item, line_item_balance, line_item_id, account_id, location_id, transfer_id, id, created_at, updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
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
		tx.TransferID,
		id,
		now,
		now,
	)
	if err != nil {
		return "", err
	}
	return id, nil
}

// GetLineItem retrieves a line item by ID.
func (r *TransactionRepository) GetLineItem(ctx context.Context, id string) (domain.LineItem, error) {
	var li domain.LineItem
	var bal sql.NullFloat64
	row := r.Pool.QueryRow(ctx, "SELECT name, balance FROM checkbook_line_items WHERE id=$1 AND active=true", id)
	if err := row.Scan(&li.Name, &bal); err != nil {
		return domain.LineItem{}, err
	}
	if bal.Valid {
		li.Balance = &bal.Float64
	}
	li.ID = id
	return li, nil
}

// UpdateLineItemBalance updates the balance of a line item.
func (r *TransactionRepository) UpdateLineItemBalance(ctx context.Context, id string, newBal float64) error {
	_, err := r.Pool.Exec(ctx, "UPDATE checkbook_line_items SET balance=$1 WHERE id=$2", newBal, id)
	return err
}

// Update updates an existing transaction.
func (r *TransactionRepository) Update(ctx context.Context, tx domain.Transaction) error {
	_, err := r.Pool.Exec(ctx, `UPDATE checkbook_transactions SET memo=$1, amount=$2, date=$3, category=$4, reconciled=$5, line_item=$6, line_item_balance=$7, line_item_id=$8, account_id=$9, location_id=$10 WHERE id=$11`,
		tx.Memo, tx.Amount, tx.Date.Format(time.RFC3339), tx.Category, tx.Reconciled, tx.LineItem, tx.LineItemBalance, tx.LineItemID, tx.AccountID, tx.LocationID, tx.ID)
	return err
}

// DeleteByID removes a transaction. If the transaction is part of a transfer (has a non‑empty transfer_id),
// all transactions sharing that transfer_id are deleted instead of just the single row.
func (r *TransactionRepository) DeleteByID(ctx context.Context, id string) error {
	// First, retrieve the transfer_id for the given transaction.
	var transferID sql.NullString
	err := r.Pool.QueryRow(ctx, "SELECT transfer_id FROM checkbook_transactions WHERE id=$1", id).Scan(&transferID)
	if err != nil {
		// Propagate any error (including sql.ErrNoRows).
		return err
	}

	// If a valid, non‑empty transfer_id exists, delete all rows sharing it.
	if transferID.Valid && strings.TrimSpace(transferID.String) != "" {
		_, err = r.Pool.Exec(ctx, "DELETE FROM checkbook_transactions WHERE transfer_id=$1", transferID.String)
		return err
	}

	// Otherwise, delete only the specific transaction.
	_, err = r.Pool.Exec(ctx, "DELETE FROM checkbook_transactions WHERE id=$1", id)
	return err
}

// Show returns a transaction by ID.
func (r *TransactionRepository) Show(ctx context.Context, id string) (domain.Transaction, error) {
	var (
		tx      domain.Transaction
		dateStr string
	)
	row := r.Pool.QueryRow(ctx, `SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id, transfer_id FROM checkbook_transactions WHERE id=$1`, id)
	if err := row.Scan(&tx.ID, &dateStr, &tx.Memo, &tx.Amount, &tx.Category, &tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID, &tx.TransferID); err != nil {
		return domain.Transaction{}, err
	}

	log.Printf("transfer_id: %s", tx.TransferID)

	if dateStr != "" {
		if parsed, err := time.Parse(time.RFC3339, dateStr); err == nil {
			tx.Date = parsed
		} else if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
			tx.Date = parsed
		} else {
			return domain.Transaction{}, fmt.Errorf("failed to parse transaction date %q: %w", dateStr, err)
		}
	}
	return tx, nil
}

// FindByTransferID returns all transactions sharing the given transfer ID.
func (r *TransactionRepository) FindByTransferID(ctx context.Context, transferID string) ([]domain.Transaction, error) {
	rows, err := r.Pool.Query(ctx, `SELECT id, amount, category, line_item_id FROM checkbook_transactions WHERE transfer_id=$1`, transferID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var txs []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.LineItemID); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return txs, nil
}
