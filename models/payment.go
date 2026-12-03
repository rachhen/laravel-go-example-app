package models

import "time"

type PaymentMethod string

const (
	PaymentCash         PaymentMethod = "cash"
	PaymentCard         PaymentMethod = "card"
	PaymentBankTransfer PaymentMethod = "bank_transfer"
	PaymentOther        PaymentMethod = "other"
)

func (m PaymentMethod) Valid() bool {
	return m == PaymentCash || m == PaymentCard || m == PaymentBankTransfer || m == PaymentOther
}

func (m PaymentMethod) Label() string {
	switch m {
	case PaymentCash:
		return "Cash"
	case PaymentCard:
		return "Card"
	case PaymentBankTransfer:
		return "Bank transfer"
	case PaymentOther:
		return "Other"
	}

	return string(m)
}

type Payment struct {
	ID          int64         `json:"id"`
	WorkspaceID int64         `json:"workspace_id"`
	OrderID     int64         `json:"order_id"`
	AmountCents int64         `json:"amount_cents"`
	Method      PaymentMethod `json:"method" db:",default"`
	Reference   *string       `json:"reference"`
	PaidAt      time.Time     `json:"paid_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`

	Order *Order `json:"order,omitzero" model:"belongs_to"`
}
