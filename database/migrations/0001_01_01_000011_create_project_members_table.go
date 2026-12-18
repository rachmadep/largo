package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectMembersTable(ctx context.Context) error {
	return schema.Create(ctx, "project_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("role").Length(20).Default("member")
		table.Timestamps()
		table.Unique("project_id", "user_id")
	})
}
