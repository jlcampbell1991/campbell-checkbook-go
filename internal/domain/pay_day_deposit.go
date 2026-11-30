package domain

import "time"

type PayDayDeposit struct {
    ID         string    `json:"id"`
    LineItemID string    `json:"lineItemId"`
    Amount     float64   `json:"amount"`
    Date       time.Time `json:"date"`
}
