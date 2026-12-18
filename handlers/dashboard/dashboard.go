package dashboard

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filter struct {
	Search   string `json:"search"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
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

	user := models.CurrentUser(r)

	allTasks, err := model.Query[models.Task]().
		WhereEq("user_id", user.ID).
		Get(r)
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

	query := model.Query[models.Task]().
		WhereEq("user_id", user.ID).
		WhereEqIf(filters.Status != "", "status", filters.Status).
		WhereEqIf(filters.Priority != "", "priority", filters.Priority)

	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereContains("title", filters.Search).
				OrWhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
					return q.WhereContains("description", filters.Search)
				})
		})
	}

	tasks, err := query.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Index", inertia.Props{
		"tasks":   tasks,
		"stats":   stats,
		"filters": filters,
	})
}
