package bootstrap

import (
	"context"
	"log/slog"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/events"
	"app/features"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/security"
	"app/workflows"
)

type SharedNotifications struct {
	UnreadCount int                   `json:"unread_count"`
	Items       []models.Notification `json:"items"`
}

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Append(security.Headers{Debug: cfg.App.Debug})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		QueryListener: func(ctx context.Context, q db.ExecutedQuery) {
			if q.Duration > 200*time.Millisecond {
				slog.WarnContext(
					ctx,
					"slow query",
					"connection", q.Connection,
					"sql", q.SQL,
					"duration", q.Duration,
				)
			}
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Listeners:  listeners.All,
		Jobs:       jobs.All,
		Workflows:  workflows.All,
		Features:   features.All,
		Searchable: []any{models.Project{}, models.Task{}, models.Comment{}},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)
	var notifications any

	if user != nil {
		unreadCount, err := model.Query[models.Notification]().
			WhereEq("user_id", user.ID).
			WhereNull("read_at").
			Count(r)
		if err != nil {
			return nil, err
		}

		items, err := model.Query[models.Notification]().
			WhereEq("user_id", user.ID).
			OrderByDesc("id").
			Limit(20).
			Get(r)
		if err != nil {
			return nil, err
		}

		sharedNotifs := SharedNotifications{
			UnreadCount: int(unreadCount),
			Items:       items,
		}
		notifications = inertia.Live(sharedNotifs, events.WorkspaceUpdated{UserID: user.ID}).
			Throttle(300 * time.Millisecond)
	}

	resolvedFeatures, err := features.ResolveMap(r, user)
	if err != nil {
		return nil, err
	}

	var workspaces []models.Workspace
	var currentWorkspaceID *int64
	if user != nil {
		var wsErr error
		workspaces, wsErr = models.AccessibleWorkspaces(r, user.ID)
		if wsErr != nil {
			return nil, wsErr
		}
		currentWorkspaceID = user.CurrentWorkspaceID
	}

	return inertia.Props{
		"name":                 config.From(r).App.Name,
		"status":               r.Session().Get("status"),
		"notifications":        notifications,
		"features":             resolvedFeatures,
		"workspaces":           workspaces,
		"current_workspace_id": currentWorkspaceID,
		"auth": inertia.Props{
			"user": user,
		},
	}, nil
}
