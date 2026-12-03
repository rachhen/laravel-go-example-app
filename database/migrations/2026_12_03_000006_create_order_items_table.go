package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Nullable().References("products").NullOnDelete()
		table.String("product_name")
		table.String("sku")
		table.BigInteger("unit_price_cents")
		table.Integer("quantity")
		table.BigInteger("line_total_cents")
		table.Timestamps()

		table.Index("order_id")
	})
}
