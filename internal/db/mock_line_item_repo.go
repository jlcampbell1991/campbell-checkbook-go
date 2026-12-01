package db

import (
	"context"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// MockLineItemRepo is a simple in‑memory mock for unit tests.
// It implements the same methods as LineItemRepository.
type MockLineItemRepo struct {
	InsertFn            func(ctx context.Context, li domain.LineItem) (string, error)
	ShowFn              func(ctx context.Context, id string) (domain.LineItem, error)
	GetTransactionsFn   func(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error)
	GetPayDayDepositsFn func(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error)
	DeleteTransactionFn func(ctx context.Context, lineItemID, txID string) error
	ListActiveFn        func(ctx context.Context) ([]domain.LineItem, error)
}

func (m *MockLineItemRepo) Show(ctx context.Context, id string) (domain.LineItem, error) {
	return m.ShowFn(ctx, id)
}

func (m *MockLineItemRepo) GetTransactions(ctx context.Context, lineItemID string, page int) ([]domain.Transaction, error) {
	return m.GetTransactionsFn(ctx, lineItemID, page)
}

func (m *MockLineItemRepo) GetPayDayDeposits(ctx context.Context, lineItemID string) ([]domain.PayDayDeposit, error) {
	return m.GetPayDayDepositsFn(ctx, lineItemID)
}

func (m *MockLineItemRepo) DeleteTransaction(ctx context.Context, lineItemID, txID string) error {
	return m.DeleteTransactionFn(ctx, lineItemID, txID)
}

func (m *MockLineItemRepo) Insert(ctx context.Context, li domain.LineItem) (string, error) {
	if m.InsertFn == nil {
		return "", nil
	}
	return m.InsertFn(ctx, li)
}

func (m *MockLineItemRepo) ListActive(ctx context.Context) ([]domain.LineItem, error) {
	if m.ListActiveFn == nil {
		return nil, nil
	}
	return m.ListActiveFn(ctx)
}
