package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAssigneeIDToTasksTable(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.ForeignID("assignee_id").Nullable().Index().References("users", "id").NullOnDelete()
	})
}
