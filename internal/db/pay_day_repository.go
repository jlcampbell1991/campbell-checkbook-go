package db

import (
    "context"
    "github.com/google/uuid"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// PayDayRepository defines methods for PayDay data access.
type PayDayRepository interface {
    // List returns all PayDays.
    List(context.Context) ([]domain.PayDay, error)
    // InsertDeposit persists a new PayDayDeposit and returns its ID.
    InsertDeposit(context.Context, domain.PayDayDeposit) (string, error)
}

// StubPayDayRepo provides a minimal in‑memory implementation for development.
type StubPayDayRepo struct{}

func NewStubPayDayRepo() PayDayRepository { return &StubPayDayRepo{} }

func (s *StubPayDayRepo) List(ctx context.Context) ([]domain.PayDay, error) {
    // Return an empty slice – UI will show an empty dropdown.
    return []domain.PayDay{}, nil
}

func (s *StubPayDayRepo) InsertDeposit(ctx context.Context, dep domain.PayDayDeposit) (string, error) {
    // Generate a simple UUID for the new deposit.
    if dep.ID == "" {
        dep.ID = uuid.New().String()
    }
    return dep.ID, nil
}
