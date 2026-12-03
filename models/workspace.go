package models

import "time"

type Workspace struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	Currency        string    `json:"currency" db:",default"`
	OrderSequence   int64     `json:"-"`
	InvoiceSequence int64     `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Memberships []Membership `json:"memberships,omitzero" model:"has_many"`
	Customers   []Customer   `json:"customers,omitzero" model:"has_many"`
	Products    []Product    `json:"products,omitzero" model:"has_many"`
	Orders      []Order      `json:"orders,omitzero" model:"has_many"`
	Invoices    []Invoice    `json:"invoices,omitzero" model:"has_many"`
}
