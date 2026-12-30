package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNoteTagTable(ctx context.Context) error {
	return schema.Create(ctx, "note_tag", func(table *schema.Blueprint) {
		table.ForeignUUID("note_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("tag_id").Constrained().CascadeOnDelete()
		table.Unique("note_id", "tag_id")
	})
}
