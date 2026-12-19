package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTimeEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "time_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("task_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable().Index()
		table.Integer("duration_seconds").Default(0)
		table.String("note").Length(255).Nullable()
		table.Timestamps()
	})
}
