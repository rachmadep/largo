package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTemplatesTable(ctx context.Context) error {
	return schema.Create(ctx, "templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("kind").Length(16)
		table.String("name").Length(120)
		table.Text("description").Nullable()
		table.String("color").Length(24).Default("indigo")
		table.String("priority").Length(16).Default("medium")
		table.String("recurrence_rule").Length(32).Nullable()
		table.Text("payload_json")
		table.Timestamps()
	})
}
