package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("notes").Nullable()
		table.Boolean("done").Default(false)
		table.DateTime("due_date").Nullable()
		table.Timestamps()
		table.SoftDeletes()
	})
}
