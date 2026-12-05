package db

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type PayDayRepository struct {
	// Existing pool for DB access
	// Added stub method InsertDeposit for Pay Day Deposits

	Pool *pgxpool.Pool
}

func NewPayDayRepository(pool *pgxpool.Pool) *PayDayRepository {
	return &PayDayRepository{Pool: pool}
}

// Index returns all active pay days ordered by name.
func (r *PayDayRepository) Index(ctx context.Context) ([]domain.PayDay, error) {
	rows, err := r.Pool.Query(ctx, "SELECT name, total, account_id, id FROM checkbook_pay_days WHERE active = true ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payDays []domain.PayDay
	for rows.Next() {
		var pd domain.PayDay
		if err := rows.Scan(&pd.Name, &pd.Total, &pd.AccountID, &pd.ID); err != nil {
			return nil, err
		}
		// Active is true by query
		pd.Active = true
		payDays = append(payDays, pd)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return payDays, nil
}

// Show returns a single PayDay by ID.
func (r *PayDayRepository) Show(ctx context.Context, id string) (domain.PayDay, error) {
	const query = `SELECT name, total, account_id, active FROM checkbook_pay_days WHERE id = $1`
	row := r.Pool.QueryRow(ctx, query, id)
	var pd domain.PayDay
	var active bool
	if err := row.Scan(&pd.Name, &pd.Total, &pd.AccountID, &active); err != nil {
		return domain.PayDay{}, err
	}
	pd.ID = id
	pd.Active = active
	return pd, nil
}

// GetDeposits returns deposits for a PayDay along with the line item name.
func (r *PayDayRepository) GetDeposits(ctx context.Context, payDayID string) ([]struct {
	domain.PayDayDeposit
	LineItemName string
}, error) {
	const query = `
SELECT deps.id, deps.line_item_id, deps.amount, deps.created_at, li.name
FROM checkbook_pay_day_deposits deps
JOIN checkbook_line_items li ON deps.line_item_id = li.id
WHERE deps.pay_day_id = $1
ORDER BY deps.created_at DESC`
	rows, err := r.Pool.Query(ctx, query, payDayID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var deps []struct {
		domain.PayDayDeposit
		LineItemName string
	}
	for rows.Next() {
		var d domain.PayDayDeposit
		var name string
		var dateStr string
		if err := rows.Scan(&d.ID, &d.LineItemID, &d.Amount, &dateStr, &name); err != nil {
			return nil, err
		}
		// parse date using same logic as transaction repo
		if dt, err := parseDate(dateStr); err != nil {
			return nil, err
		} else {
			d.Date = dt
		}
		deps = append(deps, struct {
			domain.PayDayDeposit
			LineItemName string
		}{PayDayDeposit: d, LineItemName: name})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return deps, nil
}

// InsertDeposit inserts a new PayDayDeposit (stub implementation).
func (r *PayDayRepository) InsertDeposit(ctx context.Context, dep domain.PayDayDeposit) (string, error) {
	// Stub: generate a UUID and return it.
	id := uuid.New().String()
	// In a real implementation, you'd insert into DB.
	return id, nil
}

// Insert creates a new PayDay (stub implementation) and returns its ID.
func (r *PayDayRepository) Insert(ctx context.Context, req *domain.PayDayReq) (*domain.PayDay, error) {
	id := uuid.New().String()
	pd := &domain.PayDay{ID: id, Name: req.Name, Total: req.Total, AccountID: req.AccountID, Active: true}
	// Stub does not persist.
	return pd, nil
}

// Update modifies an existing PayDay (stub implementation) and returns the updated PayDay.
func (r *PayDayRepository) Update(ctx context.Context, req *domain.PayDayReq, id string) (*domain.PayDay, error) {
	pd := &domain.PayDay{ID: id, Name: req.Name, Total: req.Total, AccountID: req.AccountID, Active: true}
	// Stub does not persist.
	return pd, nil
}
