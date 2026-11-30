package handlers

import (
    "context"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// LineItemRepo abstracts data access for line items.
type LineItemRepo interface {
    Insert(ctx context.Context, li domain.LineItem) (string, error)
    // Existing methods (Show, GetTransactions, GetPayDayDeposits, DeleteTransaction) can be added later.
}
