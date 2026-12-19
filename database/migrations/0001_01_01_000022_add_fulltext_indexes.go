package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addFullTextIndexes(ctx context.Context) error {
	if err := schema.Alter(ctx, "projects", func(table *schema.Blueprint) {
		table.FullText("description")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.FullText("description")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "comments", func(table *schema.Blueprint) {
		table.FullText("body")
	})
}
