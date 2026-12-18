package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLabelsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "labels", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Index().Constrained().CascadeOnDelete()
		table.String("name").Length(50)
		table.String("color").Length(24).Default("indigo")
		table.Timestamps()
		table.Unique("project_id", "name")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "label_task", func(table *schema.Blueprint) {
		table.ForeignID("label_id").Constrained().CascadeOnDelete()
		table.ForeignID("task_id").Constrained().CascadeOnDelete()
		table.Unique("label_id", "task_id")
	})
}
