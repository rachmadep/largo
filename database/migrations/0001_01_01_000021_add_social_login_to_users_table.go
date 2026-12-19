package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSocialLoginToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
		table.String("provider").Length(32).Nullable()
		table.String("provider_id").Length(191).Nullable()
		table.Unique("provider", "provider_id")
	})
}
