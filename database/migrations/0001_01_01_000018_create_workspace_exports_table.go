package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspaceExportsTable(ctx context.Context) error {
	return schema.Create(ctx, "workspace_exports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("project_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("format").Length(16)
		table.String("status").Length(24).Default("queued")
		table.String("workflow_run_id").Length(64).Nullable().Index()
		table.String("file_path").Length(255).Nullable()
		table.String("file_name").Length(255).Nullable()
		table.Integer("task_count").Default(0)
		table.Text("error_message").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
	})
}
