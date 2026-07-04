package queue

import "time"

const TypeOrderPlaced = "order:placed"

type OrderPlacedPayload struct {
	OrderID    string    `json:"order_id"`
	TotalCents int       `json:"total_cents"`
	ItemCount  int       `json:"item_count"`
	PlacedAt   time.Time `json:"placed_at"`
}
