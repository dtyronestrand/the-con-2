package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("task_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("file_path")
		table.Timestamps()
		table.SoftDeletes()
	})
}
