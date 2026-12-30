package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("category_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("url")
		table.String("icon").Nullable()
		table.Timestamps()
	})
}
