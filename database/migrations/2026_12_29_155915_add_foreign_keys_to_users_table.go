package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addForeignKeysToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {

	})
}
