package features

import (
	"context"

	"go.laravel.com/feature"

	"app/models"
)

type FlagMeta struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

var (
	CalendarView = feature.Define("calendar_view", func(_ context.Context, _ *models.User) (bool, error) {
		return true, nil
	})
	BulkActions = feature.Define("bulk_actions", func(_ context.Context, _ *models.User) (bool, error) {
		return true, nil
	})
	SprintRollover = feature.Define("sprint_rollover", func(_ context.Context, _ *models.User) (bool, error) {
		return true, nil
	})
	ProjectWebhooks = feature.Define("project_webhooks", func(_ context.Context, _ *models.User) (bool, error) {
		return true, nil
	})
)

var All = []feature.Definition{
	CalendarView,
	BulkActions,
	SprintRollover,
	ProjectWebhooks,
}

var Catalog = []FlagMeta{
	{
		Name:        "calendar_view",
		Label:       "Calendar View",
		Description: "Enable the monthly calendar schedule view on the Dashboard.",
	},
	{
		Name:        "bulk_actions",
		Label:       "Bulk Task Actions",
		Description: "Allow selecting multiple tasks to update status, priority, assignee, or delete in bulk.",
	},
	{
		Name:        "sprint_rollover",
		Label:       "Sprint Rollover Workflow",
		Description: "Enable durable sprint rollover automation workflows for project tasks.",
	},
	{
		Name:        "project_webhooks",
		Label:       "Project Webhooks",
		Description: "Enable outgoing HMAC-signed project webhooks and delivery logs.",
	},
}

func ResolveMap(ctx context.Context, user *models.User) (map[string]bool, error) {
	result := make(map[string]bool, len(All))
	if user == nil {
		for _, meta := range Catalog {
			result[meta.Name] = true
		}
		return result, nil
	}

	values, err := feature.For(user).All(ctx)
	if err != nil {
		return nil, err
	}

	for _, meta := range Catalog {
		if active, ok := values[meta.Name].(bool); ok {
			result[meta.Name] = active
		} else {
			result[meta.Name] = false
		}
	}

	return result, nil
}
