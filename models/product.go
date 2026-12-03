package models

import "time"

type Product struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	SKU         string    `json:"sku" db:"sku"`
	Description *string   `json:"description"`
	PriceCents  int64     `json:"price_cents"`
	Stock       int64     `json:"stock" db:",default"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}

func (p Product) InStock(quantity int64) bool {
	return p.Active && p.Stock >= quantity
}
