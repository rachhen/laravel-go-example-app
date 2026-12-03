package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount_cents")
		table.Enum("method", "cash", "card", "bank_transfer", "other").Default("card")
		table.String("reference").Nullable()
		table.Timestamp("paid_at")
		table.Timestamps()

		table.Index("order_id")
	})
}
