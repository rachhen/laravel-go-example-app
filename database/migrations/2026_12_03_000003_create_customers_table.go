package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()

		table.Unique("workspace_id", "email")
		table.Index("workspace_id", "name")
	})
}
