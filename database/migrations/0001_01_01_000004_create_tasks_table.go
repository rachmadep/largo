package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("description").Nullable()
		table.String("status").Length(32).Default("todo").Index()
		table.String("priority").Length(32).Default("medium")
		table.String("due_date").Length(10).Nullable()
		table.Timestamps()
	})
}
