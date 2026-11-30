package db

import (
    "context"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type MockLineItemRepo struct {
    InsertFn func(ctx context.Context, li domain.LineItem) (string, error)
}

func (m *MockLineItemRepo) Insert(ctx context.Context, li domain.LineItem) (string, error) {
    if m.InsertFn != nil {
        return m.InsertFn(ctx, li)
    }
    return "stub-id", nil
}
