package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSubtasksTable(ctx context.Context) error {
	return schema.Create(ctx, "subtasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("task_id").Index().Constrained().CascadeOnDelete()
		table.String("title").Length(200)
		table.Boolean("completed").Default(false)
		table.Timestamps()
	})
}
