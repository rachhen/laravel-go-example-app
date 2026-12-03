package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("sku")
		table.Text("description").Nullable()
		table.BigInteger("price_cents")
		table.Integer("stock").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Unique("workspace_id", "sku")
		table.Index("workspace_id", "active")
	})
}
