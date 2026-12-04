package domain

import "time"

type PayDay struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Total     float64   `json:"total"`
	AccountID string    `json:"accountId"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
