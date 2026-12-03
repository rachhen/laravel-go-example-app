package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Constrained().RestrictOnDelete()
		table.String("number")
		table.Enum("status", "pending", "paid", "fulfilled", "cancelled").Default("pending")
		table.BigInteger("subtotal_cents").Default(0)
		table.BigInteger("total_cents").Default(0)
		table.Text("notes").Nullable()
		table.Timestamp("placed_at")
		table.Timestamps()

		table.Unique("workspace_id", "number")
		table.Index("workspace_id", "status")
		table.Index("workspace_id", "placed_at")
	})
}
