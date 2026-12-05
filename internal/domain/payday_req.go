package domain

// PayDayReq represents the payload for creating or updating a PayDay via form submission.
type PayDayReq struct {
	Name      string  `json:"name"`
	Total     float64 `json:"total"`
	AccountID string  `json:"accountId"`
}
