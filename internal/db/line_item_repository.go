package db

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type LineItemRepository struct {
	// embed TransactionRepository for transaction operations
	txRepo *TransactionRepository

	Pool *pgxpool.Pool
}

func NewLineItemRepository(pool *pgxpool.Pool) *LineItemRepository {
	return &LineItemRepository{Pool: pool, txRepo: NewTransactionRepository(pool)}
}

// Show returns a line item by ID.
func (r *LineItemRepository) Show(ctx context.Context, id string) (domain.LineItem, error) {
	const query = `
SELECT items.name,
       (SELECT SUM(deps.amount)
          FROM checkbook_pay_day_deposits deps
          LEFT JOIN checkbook_pay_days pd ON deps.pay_day_id = pd.id
         WHERE deps.line_item_id = items.id AND pd.active = true) AS budget,
       items.balance,
       items.active,
       items.account_id,
       items.id
  FROM checkbook_line_items items
 WHERE items.id = $1`

	row := r.Pool.QueryRow(ctx, query, id)
	var li domain.LineItem
	var bal sql.NullFloat64
	var bud sql.NullFloat64
	var name, acctID, itemID string
	var active bool
	if err := row.Scan(&name, &bud, &bal, &active, &acctID, &itemID); err != nil {
		return domain.LineItem{}, err
	}
	li.ID = itemID
	li.Name = name
	li.AccountID = acctID
	li.Active = active
	if bal.Valid {
		li.Balance = &bal.Float64
	}
	if bud.Valid {
		li.Budget = &bud.Float64
	}
	return li, nil
}

// GetTransactions returns a slice of transactions for the line item and page.
func (r *LineItemRepository) GetTransactions(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
	const primaryQuery = `
SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id
  FROM checkbook_transactions
 WHERE line_item_id = $1
 ORDER BY reconciled, date DESC
 LIMIT 100 OFFSET $2`

	rows, err := r.Pool.Query(ctx, primaryQuery, lineItemID, page*100)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		var dateStr string
		if err := rows.Scan(&tx.ID, &dateStr, &tx.Memo, &tx.Amount, &tx.Category,
			&tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID); err != nil {
			return nil, err
		}
		// Parse date string into time.Time
		if dt, err := parseDate(dateStr); err != nil {
			return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
		} else {
			tx.Date = dt
		}
		txs = append(txs, tx)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// If no transactions found, attempt fallback using line_item name.
	if len(txs) == 0 {
		// Retrieve line item name.
		var name string
		if err := r.Pool.QueryRow(ctx, "SELECT name FROM checkbook_line_items WHERE id=$1", lineItemID).Scan(&name); err != nil {
			return nil, err
		}
		fallbackQuery := `
SELECT id, date, memo, amount, category, line_item_id, line_item, line_item_balance, reconciled, account_id, location_id
  FROM checkbook_transactions
 WHERE line_item = $1
 ORDER BY reconciled, date DESC
 LIMIT 100 OFFSET $2`
		fbRows, err := r.Pool.Query(ctx, fallbackQuery, name, page*100)
		if err != nil {
			return nil, err
		}
		defer fbRows.Close()
		for fbRows.Next() {
			var tx domain.Transaction
			var dateStr string
			if err := fbRows.Scan(&tx.ID, &dateStr, &tx.Memo, &tx.Amount, &tx.Category,
				&tx.LineItemID, &tx.LineItem, &tx.LineItemBalance, &tx.Reconciled, &tx.AccountID, &tx.LocationID); err != nil {
				return nil, err
			}
			if dt, err := parseDate(dateStr); err != nil {
				return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
			} else {
				tx.Date = dt
			}
			txs = append(txs, tx)
		}
		if err := fbRows.Err(); err != nil {
			return nil, err
		}
	}
	return txs, nil
}

// GetPayDayDeposits returns a slice of pay day deposits for the line item.
func (r *LineItemRepository) GetPayDayDeposits(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
	const query = `
SELECT deps.id, deps.pay_day_id, pd.name, deps.line_item_id, li.name, deps.amount, deps.created_at
  FROM checkbook_pay_day_deposits deps
  JOIN checkbook_pay_days pd   ON deps.pay_day_id = pd.id
  JOIN checkbook_line_items li ON deps.line_item_id = li.id
 WHERE deps.line_item_id = $1
 ORDER BY deps.created_at DESC`

	rows, err := r.Pool.Query(ctx, query, lineItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deps []domain.PayDayDeposit
	for rows.Next() {
		var d domain.PayDayDeposit
		var dateStr string
		var payDayID, payDayName, lineItemName string
		if err := rows.Scan(&d.ID, &payDayID, &payDayName, &d.LineItemID, &lineItemName, &d.Amount, &dateStr); err != nil {
			return nil, err
		}
		d.PayDayID = payDayID
		d.PayDayName = payDayName
		d.LineItemName = lineItemName
		if dt, err := parseDate(dateStr); err != nil {
			return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
		} else {
			d.Date = dt
		}
		deps = append(deps, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return deps, nil
}

// ListActive returns all active line items.
func (r *LineItemRepository) ListActive(ctx context.Context) ([]domain.LineItem, error) {
	const query = `SELECT id, name, balance FROM checkbook_line_items WHERE active = true ORDER BY name`
	rows, err := r.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.LineItem
	for rows.Next() {
		var li domain.LineItem
		var bal sql.NullFloat64
		if err := rows.Scan(&li.ID, &li.Name, &bal); err != nil {
			return nil, err
		}
		if bal.Valid {
			li.Balance = &bal.Float64
		}
		items = append(items, li)
	}
	return items, rows.Err()
}

// ListActiveWithBudget returns active line items with their calculated budget.
func (r *LineItemRepository) ListActiveWithBudget(ctx context.Context) ([]domain.LineItem, error) {
	const query = `SELECT items.id, items.name, items.balance, items.active, items.account_id,
        (SELECT SUM(deps.amount)
           FROM checkbook_pay_day_deposits deps
           LEFT JOIN checkbook_pay_days pd ON deps.pay_day_id = pd.id
           WHERE deps.line_item_id = items.id AND pd.active = true) AS budget
     FROM checkbook_line_items items
     WHERE items.active = true
     ORDER BY items.name`
	rows, err := r.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.LineItem
	for rows.Next() {
		var li domain.LineItem
		var bal sql.NullFloat64
		var bud sql.NullFloat64
		if err := rows.Scan(&li.ID, &li.Name, &bal, &li.Active, &li.AccountID, &bud); err != nil {
			return nil, err
		}
		if bal.Valid {
			li.Balance = &bal.Float64
		}
		if bud.Valid {
			li.Budget = &bud.Float64
		}
		items = append(items, li)
	}
	return items, rows.Err()
}

// DeleteTransaction removes a transaction belonging to this line item.
func (r *LineItemRepository) DeleteTransaction(ctx context.Context, lineItemID, txID string) error {
	// Deleting a transaction does not require the lineItemID for the repository; we simply delete by transaction ID.
	return r.txRepo.DeleteByID(ctx, txID)
}

// Insert creates a new line item and returns its ID.
func (r *LineItemRepository) Insert(ctx context.Context, li domain.LineItem) (string, error) {
	// NOTE: set active to true so new line items appear in account listings
	const query = `INSERT INTO checkbook_line_items (id, name, balance, account_id, active) VALUES ($1, $2, $3, $4, true) RETURNING id`
	newID := uuid.New().String()
	var bal interface{}
	if li.Balance != nil {
		bal = *li.Balance
	} else {
		bal = nil
	}
	var id string
	if err := r.Pool.QueryRow(ctx, query, newID, li.Name, bal, li.AccountID).Scan(&id); err != nil {
		return "", err
	}
	return id, nil
}
