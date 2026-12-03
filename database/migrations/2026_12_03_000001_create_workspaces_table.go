package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTable(ctx context.Context) error {
	return schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("currency").Default("USD")
		table.BigInteger("order_sequence").Default(0)
		table.BigInteger("invoice_sequence").Default(0)
		table.Timestamps()
	})
}
