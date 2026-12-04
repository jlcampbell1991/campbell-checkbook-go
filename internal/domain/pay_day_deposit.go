package domain

import "time"

type PayDayDeposit struct {
	PayDayID     string    `json:"payDayId,omitempty"`
	PayDayName   string    `json:"payDayName,omitempty"`
	LineItemName string    `json:"lineItemName,omitempty"`
	ID           string    `json:"id"`
	LineItemID   string    `json:"lineItemId"`
	Amount       float64   `json:"amount"`
	Date         time.Time `json:"date"`
}
