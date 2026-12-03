package db

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jlcampbell1991/campbell-checkbook-go/internal/domain"
)

type PayDayRepository struct {
    Pool *pgxpool.Pool
}

func NewPayDayRepository(pool *pgxpool.Pool) *PayDayRepository {
    return &PayDayRepository{Pool: pool}
}

// Index returns all active pay days ordered by name.
func (r *PayDayRepository) Index(ctx context.Context) ([]domain.PayDay, error) {
    rows, err := r.Pool.Query(ctx, "SELECT name, total, account_id, id FROM checkbook_pay_days WHERE active = true ORDER BY name")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var payDays []domain.PayDay
    for rows.Next() {
        var pd domain.PayDay
        if err := rows.Scan(&pd.Name, &pd.Total, &pd.AccountID, &pd.ID); err != nil {
            return nil, err
        }
        // Active is true by query
        pd.Active = true
        payDays = append(payDays, pd)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }
    return payDays, nil
}
