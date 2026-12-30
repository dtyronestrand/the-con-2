package models

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// SoftDelete keeps the row so the sync server can tell other devices it was deleted...
func SoftDelete[T any](ctx context.Context, m *T) error {
	return model.Update(ctx, m, db.Values{"deleted_at": date.Now(ctx)})
}
