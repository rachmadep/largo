package dashboard

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type Filter struct {
	Search    string `json:"search"`
	Status    string `json:"status"`
	Priority  string `json:"priority"`
	ProjectID string `json:"project_id"`
	LabelID   string `json:"label_id"`
	View      string `json:"view"`
}

func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}

	validStatuses := []string{models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone}
	if !slices.Contains(validStatuses, filters.Status) {
		filters.Status = ""
	}

	validPriorities := []string{models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh}
	if !slices.Contains(validPriorities, filters.Priority) {
		filters.Priority = ""
	}

	if filters.View != "board" && filters.View != "list" && filters.View != "calendar" {
		filters.View = ""
	}

	var parsedProjectID int64
	if filters.ProjectID != "" && filters.ProjectID != "none" {
		id, parseErr := strconv.ParseInt(filters.ProjectID, 10, 64)
		if parseErr != nil || id <= 0 {
			filters.ProjectID = ""
		} else {
			parsedProjectID = id
		}
	}

	var parsedLabelID int64
	if filters.LabelID != "" {
		id, parseErr := strconv.ParseInt(filters.LabelID, 10, 64)
		if parseErr != nil || id <= 0 {
			filters.LabelID = ""
		} else {
			parsedLabelID = id
		}
	}

	user := models.CurrentUser(r)

	accessibleIDs, err := models.ScopedAccessibleProjectIDs(r, user)
	if err != nil {
		return web.Fail(err)
	}

	projects := []models.Project{}
	if len(accessibleIDs) > 0 {
		projects, err = model.Query[models.Project]().
			WhereIn("id", accessibleIDs).
			With("user").
			WithWhere("members", func(q *model.Builder[models.ProjectMember]) *model.Builder[models.ProjectMember] {
				return q.With("user").OrderBy("id")
			}).
			WithWhere("invitations", func(q *model.Builder[models.ProjectInvitation]) *model.Builder[models.ProjectInvitation] {
				return q.WhereNull("accepted_at").OrderByDesc("id")
			}).
			WithWhere("labels", func(q *model.Builder[models.Label]) *model.Builder[models.Label] {
				return q.OrderBy("name").OrderBy("id")
			}).
			WithCount("tasks").
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	scopeQuery := func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
		if user.CurrentWorkspaceID != nil {
			if len(accessibleIDs) == 0 {
				return q.WhereEq("id", -1)
			}
			return q.WhereIn("project_id", accessibleIDs)
		}
		if len(accessibleIDs) == 0 {
			return q.WhereEq("user_id", user.ID)
		}
		return q.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	cacheScope := filters.ProjectID
	if user.CurrentWorkspaceID != nil {
		cacheScope = fmt.Sprintf("ws%d:%s", *user.CurrentWorkspaceID, filters.ProjectID)
	}

	stats, err := actions.CachedDashboardStats(r, user.ID, cacheScope, func(ctx context.Context) (actions.DashboardStats, error) {
		statsQuery := scopeQuery(model.Query[models.Task]())
		if filters.ProjectID == "none" {
			statsQuery = statsQuery.WhereEq("user_id", user.ID).WhereNull("project_id")
		} else if parsedProjectID > 0 {
			statsQuery = statsQuery.WhereEq("project_id", parsedProjectID)
		}

		allTasks, err := statsQuery.Get(ctx)
		if err != nil {
			return actions.DashboardStats{}, err
		}

		res := actions.DashboardStats{Total: len(allTasks)}
		for _, task := range allTasks {
			switch task.Status {
			case models.TaskStatusTodo:
				res.Todo++
			case models.TaskStatusInProgress:
				res.InProgress++
			case models.TaskStatusDone:
				res.Done++
			}
			if task.Priority == models.TaskPriorityHigh && task.Status != models.TaskStatusDone {
				res.HighPriority++
			}
		}
		return res, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	query := scopeQuery(model.Query[models.Task]()).
		WhereEqIf(filters.Status != "", "status", filters.Status).
		WhereEqIf(filters.Priority != "", "priority", filters.Priority)

	if filters.ProjectID == "none" {
		query = query.WhereEq("user_id", user.ID).WhereNull("project_id")
	} else if parsedProjectID > 0 {
		query = query.WhereEq("project_id", parsedProjectID)
	}

	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereContains("title", filters.Search).
				OrWhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
					return q.WhereContains("description", filters.Search)
				})
		})
	}

	emptyFromLabel := false
	if parsedLabelID > 0 {
		labeledIDs, err := db.Table("label_task").WhereEq("label_id", parsedLabelID).Pluck[int64](r, "task_id")
		if err != nil {
			return web.Fail(err)
		}
		if len(labeledIDs) == 0 {
			emptyFromLabel = true
		} else {
			query = query.WhereIn("id", labeledIDs)
		}
	}

	tasks := []models.Task{}
	if !emptyFromLabel {
		tasks, err = query.
			With("project", "assignee").
			WithWhere("labels", func(q *model.Builder[models.Label]) *model.Builder[models.Label] {
				return q.OrderBy("name").OrderBy("id")
			}).
			WithWhere("subtasks", func(q *model.Builder[models.Subtask]) *model.Builder[models.Subtask] {
				return q.OrderBy("id")
			}).
			WithWhere("comments", func(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
				return q.With("user").OrderByDesc("id")
			}).
			WithWhere("attachments", func(q *model.Builder[models.Attachment]) *model.Builder[models.Attachment] {
				return q.OrderByDesc("id")
			}).
			WithWhere("time_entries", func(q *model.Builder[models.TimeEntry]) *model.Builder[models.TimeEntry] {
				return q.With("user").OrderByDesc("id")
			}).
			OrderByDesc("created_at").
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	liveEvent := events.WorkspaceUpdated{UserID: user.ID}

	return inertia.Render("Dashboard/Index", inertia.Props{
		"tasks":    inertia.Live(tasks, liveEvent).Throttle(300 * time.Millisecond),
		"stats":    inertia.Live(stats, liveEvent).Throttle(300 * time.Millisecond),
		"filters":  filters,
		"projects": inertia.Live(projects, liveEvent).Throttle(300 * time.Millisecond),
		"colors":   models.ProjectColors,
	})
}
