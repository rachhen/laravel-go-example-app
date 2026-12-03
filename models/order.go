package models

import "time"

type OrderStatus string

const (
	OrderPending   OrderStatus = "pending"
	OrderPaid      OrderStatus = "paid"
	OrderFulfilled OrderStatus = "fulfilled"
	OrderCancelled OrderStatus = "cancelled"
)

func (s OrderStatus) Valid() bool {
	return s == OrderPending || s == OrderPaid || s == OrderFulfilled || s == OrderCancelled
}

func (s OrderStatus) Label() string {
	switch s {
	case OrderPending:
		return "Pending"
	case OrderPaid:
		return "Paid"
	case OrderFulfilled:
		return "Fulfilled"
	case OrderCancelled:
		return "Cancelled"
	}

	return string(s)
}

type Order struct {
	ID            int64       `json:"id"`
	WorkspaceID   int64       `json:"workspace_id"`
	CustomerID    int64       `json:"customer_id"`
	Number        string      `json:"number"`
	Status        OrderStatus `json:"status" db:",default"`
	SubtotalCents int64       `json:"subtotal_cents" db:",default"`
	TotalCents    int64       `json:"total_cents" db:",default"`
	Notes         *string     `json:"notes"`
	PlacedAt      time.Time   `json:"placed_at"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`

	Customer      *Customer    `json:"customer,omitzero" model:"belongs_to"`
	Items         []OrderItem  `json:"items,omitzero" model:"has_many"`
	Payments      []Payment    `json:"payments,omitzero" model:"has_many"`
	Events        []OrderEvent `json:"events,omitzero" model:"has_many"`
	Invoice       *Invoice     `json:"invoice,omitzero" model:"has_one"`
	PaymentsCents *int64       `json:"payments_cents,omitzero" model:"sum=payments.amount_cents"`
	ItemsCount    *int         `json:"items_count,omitzero" model:"count"`
}

func (o Order) CanEdit() bool {
	return o.Status == OrderPending || o.Status == OrderPaid
}

func (o Order) CanCancel() bool {
	return o.Status == OrderPending || o.Status == OrderPaid
}

func (o Order) CanFulfill() bool {
	return o.Status == OrderPaid
}

func (o Order) PaidCents() int64 {
	if o.PaymentsCents == nil {
		return 0
	}

	return *o.PaymentsCents
}

func (o Order) BalanceCents() int64 {
	balance := o.TotalCents - o.PaidCents()
	if balance < 0 {
		return 0
	}

	return balance
}
