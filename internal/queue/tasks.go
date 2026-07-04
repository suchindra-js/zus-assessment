package queue

import "time"

const TypeOrderPlaced = "order:placed"

type OrderPlacedItem struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type OrderPlacedPayload struct {
	OrderID   string            `json:"order_id"`
	Status    string            `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	Items     []OrderPlacedItem `json:"items"`
}
