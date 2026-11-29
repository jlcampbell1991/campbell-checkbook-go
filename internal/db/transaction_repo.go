package db

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type TransactionRepository struct {
	Pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{Pool: pool}
}

// Index returns a slice of transactions for the given page.
// Pagination is not yet implemented; page is ignored and an empty slice is returned.
func (r *TransactionRepository) Index(page int) ([]domain.Transaction, error) {
	// TODO: implement proper query with LIMIT/OFFSET based on page.
	return []domain.Transaction{}, nil
}

// GetAll returns all transactions for CSV download (stub).
func (r *TransactionRepository) GetAll() ([]domain.Transaction, error) {
	return []domain.Transaction{}, nil
}
