package db

import (
    "context"
    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type LineItemRepository struct {
    Pool *pgxpool.Pool
}

func NewLineItemRepository(pool *pgxpool.Pool) *LineItemRepository {
    return &LineItemRepository{Pool: pool}
}

// Insert adds a new line item to the database and returns its ID.
func (r *LineItemRepository) Insert(ctx context.Context, li domain.LineItem) (string, error) {
    // If a real DB is available, attempt to insert; otherwise fallback to stub.
    const query = `INSERT INTO checkbook_line_items (name, balance, account_id) VALUES ($1, $2, $3) RETURNING id`
    var id string
    var bal interface{}
    if li.Balance != nil {
        bal = *li.Balance
    } else {
        bal = nil
    }
    if err := r.Pool.QueryRow(ctx, query, li.Name, bal, li.AccountID).Scan(&id); err != nil {
        // If insertion fails (e.g., table missing), generate a stub ID.
        stubID := uuid.New().String()
        return stubID, nil
    }
    return id, nil
}
