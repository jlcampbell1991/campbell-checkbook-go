package domain

import "time"

type PayDay struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Total     float64   `json:"total"`
    AccountID string    `json:"accountId"`
    CreatedAt time.Time `json:"createdAt,omitempty"`
    UpdatedAt time.Time `json:"updatedAt,omitempty"`
    Active    bool      `json:"active"`
}
