package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("content").Nullable()
		table.String("color").Default("#0056c5")
		table.Boolean("pinned").Default(false)
		table.Boolean("archived").Default(false)
		table.JSON("demoted_tasks").Default("[]")
		table.Timestamps()
		table.SoftDeletes()
	})
}
