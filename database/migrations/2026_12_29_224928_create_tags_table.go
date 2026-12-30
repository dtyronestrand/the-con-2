package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTable(ctx context.Context) error {
	return schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.Timestamps()
		table.SoftDeletes()
	})
}
