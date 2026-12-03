package domain

// PayDay represents a scheduled payday.
type PayDay struct {
    ID   string `json:"id"`
    Name string `json:"name"`
    // Date is optional; kept as string for simplicity in the stub UI.
    Date string `json:"date"`
}
