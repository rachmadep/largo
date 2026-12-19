package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRecurrenceToTasksTable(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.String("recurrence_rule").Length(32).Nullable()
		table.Integer("recurrence_interval").Default(1)
		table.String("next_recurrence_at").Length(10).Nullable().Index()
		table.ForeignID("recurrence_parent_id").Nullable().Index().References("tasks").NullOnDelete()
	})
}
