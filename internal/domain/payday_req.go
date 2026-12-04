package domain

type PayDayReq struct {
	Name      string  `json:"name"`
	Total     float64 `json:"total"`
	AccountID string  `json:"accountId"`
}
