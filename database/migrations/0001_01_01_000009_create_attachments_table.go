package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("task_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name").Length(255)
		table.String("path").Length(500)
		table.String("mime_type").Length(120)
		table.BigInteger("size")
		table.Timestamps()
	})
}
