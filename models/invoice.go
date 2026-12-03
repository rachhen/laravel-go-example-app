package models

import "time"

type Invoice struct {
	ID          int64      `json:"id"`
	WorkspaceID int64      `json:"workspace_id"`
	OrderID     int64      `json:"order_id"`
	Number      string     `json:"number"`
	TotalCents  int64      `json:"total_cents"`
	IssuedAt    time.Time  `json:"issued_at"`
	DueAt       *time.Time `json:"due_at"`
	Notes       *string    `json:"notes"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Order     *Order     `json:"order,omitzero" model:"belongs_to"`
	Workspace *Workspace `json:"workspace,omitzero" model:"belongs_to"`
}

func (i Invoice) IsOverdue(at time.Time) bool {
	return i.DueAt != nil && i.DueAt.Before(at)
}
