package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "sub_tasks", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("task_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("done").Default(false)
		table.Timestamps()
		table.SoftDeletes()
	})
}
