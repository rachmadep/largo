package dashboard

import (
	"slices"
	"strconv"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Filter struct {
	Search    string `json:"search"`
	Status    string `json:"status"`
	Priority  string `json:"priority"`
	ProjectID string `json:"project_id"`
	View      string `json:"view"`
}

type Stats struct {
	Total        int `json:"total"`
	Todo         int `json:"todo"`
	InProgress   int `json:"in_progress"`
	Done         int `json:"done"`
	HighPriority int `json:"high_priority"`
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

	if filters.View != "board" && filters.View != "list" {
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

	user := models.CurrentUser(r)

	accessibleIDs, err := models.AccessibleProjectIDs(r, user.ID)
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
			WithCount("tasks").
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	scopeQuery := func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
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

	statsQuery := scopeQuery(model.Query[models.Task]())
	if filters.ProjectID == "none" {
		statsQuery = statsQuery.WhereEq("user_id", user.ID).WhereNull("project_id")
	} else if parsedProjectID > 0 {
		statsQuery = statsQuery.WhereEq("project_id", parsedProjectID)
	}

	allTasks, err := statsQuery.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stats := Stats{Total: len(allTasks)}
	for _, task := range allTasks {
		switch task.Status {
		case models.TaskStatusTodo:
			stats.Todo++
		case models.TaskStatusInProgress:
			stats.InProgress++
		case models.TaskStatusDone:
			stats.Done++
		}
		if task.Priority == models.TaskPriorityHigh && task.Status != models.TaskStatusDone {
			stats.HighPriority++
		}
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

	tasks, err := query.
		With("project", "assignee").
		WithWhere("subtasks", func(q *model.Builder[models.Subtask]) *model.Builder[models.Subtask] {
			return q.OrderBy("id")
		}).
		WithWhere("comments", func(q *model.Builder[models.Comment]) *model.Builder[models.Comment] {
			return q.With("user").OrderByDesc("id")
		}).
		WithWhere("attachments", func(q *model.Builder[models.Attachment]) *model.Builder[models.Attachment] {
			return q.OrderByDesc("id")
		}).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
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
