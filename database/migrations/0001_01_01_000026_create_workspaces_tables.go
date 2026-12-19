package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").Index().References("users").CascadeOnDelete()
		table.String("name").Length(100)
		table.String("slug").Length(120).Unique()
		table.String("color").Length(24).Default("indigo")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "workspace_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("role").Length(20).Default("member")
		table.Timestamps()
		table.Unique("workspace_id", "user_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("current_workspace_id").Nullable().Index().References("workspaces").NullOnDelete()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "projects", func(table *schema.Blueprint) {
		table.ForeignID("workspace_id").Nullable().Index().References("workspaces").NullOnDelete()
	})
}
