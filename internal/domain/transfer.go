package domain

import "time"

// Transfer represents a movement of funds between two line items.
type Transfer struct {
    ID               string    `json:"id"`
    Date             time.Time `json:"date"`
    Memo             string    `json:"memo"`
    Amount           float64   `json:"amount"`
    SourceLineItemID string    `json:"source_line_item_id"`
    DestLineItemID   string    `json:"dest_line_item_id"`
    // Optional human‑readable names for UI rendering.
    SourceLineItem string `json:"source_line_item,omitempty"`
    DestLineItem   string `json:"dest_line_item,omitempty"`
    Reconciled     bool   `json:"reconciled"`
}
