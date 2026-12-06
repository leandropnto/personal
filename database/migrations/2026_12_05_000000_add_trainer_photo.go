package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTrainerPhoto(ctx context.Context) error {
	return schema.Alter(ctx, "trainers", func(table *schema.Blueprint) {
		table.String("photo_path").Nullable()
	})
}
