package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebhooksTables(ctx context.Context) error {
	if err := schema.Create(ctx, "webhooks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Index().Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Index().Constrained().CascadeOnDelete()
		table.String("name").Length(120)
		table.String("url").Length(500)
		table.String("secret").Length(128)
		table.String("events").Length(255)
		table.Boolean("active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "webhook_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("webhook_id").Index().Constrained().CascadeOnDelete()
		table.String("event").Length(80)
		table.Integer("status_code").Nullable()
		table.Boolean("success").Default(false)
		table.Integer("duration_ms").Default(0)
		table.Text("request_payload")
		table.Text("response_body").Nullable()
		table.Text("error_message").Nullable()
		table.Timestamps()
	})
}
