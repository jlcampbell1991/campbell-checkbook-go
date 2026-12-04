package db

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
	"time"
)

type PayDayRepository struct {
	Pool *pgxpool.Pool
}

func NewPayDayRepository(pool *pgxpool.Pool) *PayDayRepository {
	return &PayDayRepository{Pool: pool}
}

// Index returns all pay days (stub implementation).
func (r *PayDayRepository) Index(ctx context.Context) ([]domain.PayDay, error) {
	// Stub: return empty slice.
	return []domain.PayDay{}, nil
}

// Show returns a single pay day by ID (stub).
func (r *PayDayRepository) Show(ctx context.Context, id string) (domain.PayDay, error) {
	// Stub: not found error.
	return domain.PayDay{}, fmt.Errorf("pay day not found")
}

// Insert creates a new pay day and returns it.
func (r *PayDayRepository) Insert(ctx context.Context, req *domain.PayDayReq) (*domain.PayDay, error) {
	// Stub: generate UUID and timestamps.
	now := time.Now()
	pd := &domain.PayDay{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Total:     req.Total,
		AccountID: req.AccountID,
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// Real DB insert omitted.
	return pd, nil
}

// Update modifies an existing pay day.
func (r *PayDayRepository) Update(ctx context.Context, req *domain.PayDayReq, id string) (*domain.PayDay, error) {
	now := time.Now()
	pd := &domain.PayDay{
		ID:        id,
		Name:      req.Name,
		Total:     req.Total,
		AccountID: req.AccountID,
		Active:    true,
		UpdatedAt: now,
	}
	// Real DB update omitted.
	return pd, nil
}

// GetDeposits returns deposits for a pay day (stub).
func (r *PayDayRepository) GetDeposits(ctx context.Context, payDayID string) ([]struct {
	domain.PayDayDeposit
	LineItemName string
}, error) {
	return []struct {
		domain.PayDayDeposit
		LineItemName string
	}{}, nil
}
