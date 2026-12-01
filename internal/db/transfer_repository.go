package db

import (
    "context"
    "github.com/google/uuid"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
    "github.com/jackc/pgx/v5/pgxpool"
)

// TransferRepository provides a stub implementation for Transfer persistence.
type TransferRepository struct {
    // In a real implementation this would hold a DB connection/pool.
    // For now it is empty because the schema does not yet exist.
}

// NewTransferRepository constructs a new TransferRepository.
func NewTransferRepository(pool *pgxpool.Pool) *TransferRepository {
    // The pool argument is omitted for now; keep signature compatible with other repos.
    return &TransferRepository{}
}

// Insert creates a new transfer and returns its generated ID.
func (r *TransferRepository) Insert(ctx context.Context, t domain.Transfer) (string, error) {
    // Stub – generate a UUID and pretend the insert succeeded.
    id := uuid.New().String()
    return id, nil
}

// Show returns a transfer by ID. Stub returns zero value.
func (r *TransferRepository) Show(ctx context.Context, id string) (domain.Transfer, error) {
    return domain.Transfer{}, nil
}
