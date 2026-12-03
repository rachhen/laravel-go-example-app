package models

import "time"

type Customer struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	Email       *string   `json:"email"`
	Phone       *string   `json:"phone"`
	Notes       *string   `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Workspace   *Workspace `json:"workspace,omitzero" model:"belongs_to"`
	Orders      []Order    `json:"orders,omitzero" model:"has_many"`
	OrdersCount *int       `json:"orders_count,omitzero" model:"count"`
}

func (c Customer) DisplayEmail() string {
	if c.Email == nil {
		return ""
	}

	return *c.Email
}

func (c Customer) DisplayPhone() string {
	if c.Phone == nil {
		return ""
	}

	return *c.Phone
}
