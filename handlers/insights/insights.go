package insights

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	payload, err := actions.CachedInsights(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	liveEvent := events.WorkspaceUpdated{UserID: user.ID}

	return inertia.Render("Insights/Index", inertia.Props{
		"summary":           inertia.Live(payload.Summary, liveEvent).Throttle(300 * time.Millisecond),
		"project_breakdown": inertia.Live(payload.ProjectBreakdown, liveEvent).Throttle(300 * time.Millisecond),
		"assignee_workload": inertia.Live(payload.AssigneeWorkload, liveEvent).Throttle(300 * time.Millisecond),
		"daily_trend":       inertia.Live(payload.DailyTrend, liveEvent).Throttle(300 * time.Millisecond),
		"overdue_tasks":     inertia.Live(payload.OverdueTasks, liveEvent).Throttle(300 * time.Millisecond),
		"activities":        inertia.Live(payload.Activities, liveEvent).Throttle(300 * time.Millisecond),
		"time_summary":      inertia.Live(payload.TimeSummary, liveEvent).Throttle(300 * time.Millisecond),
	})
}
