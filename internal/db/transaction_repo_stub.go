package db

import (
    "context"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

// Stub CRUD methods for TransactionRepository.
func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (string, error) {
    // Stub implementation returns a placeholder ID.
    return "stub-id", nil
}

func (r *TransactionRepository) Show(ctx context.Context, id string) (domain.Transaction, error) {
    return domain.Transaction{}, nil
}

func (r *TransactionRepository) Update(ctx context.Context, tx domain.Transaction) error {
    return nil
}

func (r *TransactionRepository) Delete(ctx context.Context, id string) error {
    return nil
}
