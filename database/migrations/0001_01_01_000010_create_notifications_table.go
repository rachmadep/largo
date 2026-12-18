package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("task_id").Nullable().Index().Constrained().NullOnDelete()
		table.String("kind").Length(40)
		table.String("title").Length(255)
		table.Text("body")
		table.String("action_url").Nullable().Length(500)
		table.Timestamp("read_at").Nullable()
		table.Timestamps()
		table.Index("user_id", "read_at")
	})
}
