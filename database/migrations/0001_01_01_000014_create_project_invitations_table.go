package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "project_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("inviter_id").Index().References("users").CascadeOnDelete()
		table.String("email").Length(255).Index()
		table.String("role").Length(20).Default("member")
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()
		table.Index("project_id", "email")
	})
}
