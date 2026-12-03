package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.Text("description")
		table.Timestamps()

		table.Index("order_id", "created_at")
	})
}
