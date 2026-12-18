package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsTable(ctx context.Context) error {
	return schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Text("description").Nullable()
		table.String("color").Length(32).Default("indigo")
		table.Timestamps()

		table.Unique("user_id", "name")
	})
}
