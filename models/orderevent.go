package models

import "time"

type OrderEvent struct {
	ID          int64     `json:"id"`
	OrderID     int64     `json:"order_id"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Order *Order `json:"order,omitzero" model:"belongs_to"`
}
