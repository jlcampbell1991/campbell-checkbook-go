package db

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type LineItemRepository struct {
    Pool *pgxpool.Pool
}

func NewLineItemRepository(pool *pgxpool.Pool) *LineItemRepository {
    return &LineItemRepository{Pool: pool}
}

// Show returns a line item by ID. Stub implementation returns empty struct.
func (r *LineItemRepository) Show(ctx context.Context, id string) (domain.LineItem, error) {
    return domain.LineItem{}, nil
}

// GetTransactions returns a slice of transactions for the line item and page. Stub returns empty slice.
func (r *LineItemRepository) GetTransactions(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
    return []domain.Transaction{}, nil
}

// GetPayDayDeposits returns a slice of pay day deposits for the line item. Stub returns empty slice.
func (r *LineItemRepository) GetPayDayDeposits(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
    return []domain.PayDayDeposit{}, nil
}
