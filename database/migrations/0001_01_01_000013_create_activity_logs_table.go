package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivityLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Nullable().Index().Constrained().NullOnDelete()
		table.ForeignID("task_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("action").Length(60)
		table.String("subject_type").Length(40)
		table.String("subject_title").Length(255)
		table.Text("details").Nullable()
		table.Timestamps()
		table.Index("project_id", "created_at")
	})
}
