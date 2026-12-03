package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoicesTable(ctx context.Context) error {
	return schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.String("number")
		table.BigInteger("total_cents")
		table.Timestamp("issued_at")
		table.Timestamp("due_at").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Unique("workspace_id", "number")
		table.Unique("order_id")
	})
}
