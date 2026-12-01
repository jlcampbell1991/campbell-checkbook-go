package db

import (
    "context"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// MockTransferRepo is an in‑memory mock used by unit tests.
type MockTransferRepo struct {
    InsertFn func(ctx context.Context, t domain.Transfer) (string, error)
    ShowFn   func(ctx context.Context, id string) (domain.Transfer, error)
}

func (m *MockTransferRepo) Insert(ctx context.Context, t domain.Transfer) (string, error) {
    if m.InsertFn == nil {
        return "", nil
    }
    return m.InsertFn(ctx, t)
}

func (m *MockTransferRepo) Show(ctx context.Context, id string) (domain.Transfer, error) {
    if m.ShowFn == nil {
        return domain.Transfer{}, nil
    }
    return m.ShowFn(ctx, id)
}
