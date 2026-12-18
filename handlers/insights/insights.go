package insights

import (
	"cmp"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type Summary struct {
	TotalTasks         int `json:"total_tasks"`
	CompletedTasks     int `json:"completed_tasks"`
	CompletionRate     int `json:"completion_rate"`
	InProgressTasks    int `json:"in_progress_tasks"`
	OverdueCount       int `json:"overdue_count"`
	DueSoonCount       int `json:"due_soon_count"`
	HighPriorityOpen   int `json:"high_priority_open"`
	SharedProjects     int `json:"shared_projects_count"`
	CompletedLast7Days int `json:"completed_last_7_days"`
}

type ProjectBreakdown struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Color          string `json:"color"`
	Total          int    `json:"total"`
	Todo           int    `json:"todo"`
	InProgress     int    `json:"in_progress"`
	Done           int    `json:"done"`
	Overdue        int    `json:"overdue"`
	CompletionRate int    `json:"completion_rate"`
	MemberCount    int    `json:"member_count"`
	IsShared       bool   `json:"is_shared"`
}

type AssigneeWorkload struct {
	UserID       *int64 `json:"user_id"`
	Name         string `json:"name"`
	Total        int    `json:"total"`
	Todo         int    `json:"todo"`
	InProgress   int    `json:"in_progress"`
	Done         int    `json:"done"`
	HighPriority int    `json:"high_priority"`
}

type DailyTrendPoint struct {
	Date       string `json:"date"`
	Label      string `json:"label"`
	Created    int    `json:"created"`
	Completed  int    `json:"completed"`
	Activities int    `json:"activities"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	now := date.Now(r)
	todayStr := now.Format("2006-01-02")
	tomorrowStr := now.AddDate(0, 0, 1).Format("2006-01-02")
	sevenDaysStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -6)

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
			OrderBy("name").
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	taskQuery := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		taskQuery = taskQuery.WhereEq("user_id", user.ID)
	} else {
		taskQuery = taskQuery.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	tasks, err := taskQuery.
		With("project", "assignee").
		OrderBy("due_date").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activityQuery := model.Query[models.ActivityLog]()
	if len(accessibleIDs) == 0 {
		activityQuery = activityQuery.WhereEq("user_id", user.ID)
	} else {
		activityQuery = activityQuery.WhereGroup(func(g *model.Builder[models.ActivityLog]) *model.Builder[models.ActivityLog] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.ActivityLog]) *model.Builder[models.ActivityLog] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	activities, err := activityQuery.
		With("user", "project").
		OrderByDesc("id").
		Limit(25).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	trend := make([]DailyTrendPoint, 7)
	trendIndex := make(map[string]int, 7)
	for i := range 7 {
		day := sevenDaysStart.AddDate(0, 0, i)
		key := day.Format("2006-01-02")
		trend[i] = DailyTrendPoint{
			Date:  key,
			Label: day.Format("Mon"),
		}
		trendIndex[key] = i
	}

	summary := Summary{
		TotalTasks: len(tasks),
	}

	projectStats := make(map[int64]*ProjectBreakdown, len(projects))
	for _, p := range projects {
		isShared := p.UserID != user.ID || len(p.Members) > 0
		if isShared {
			summary.SharedProjects++
		}
		projectStats[p.ID] = &ProjectBreakdown{
			ID:          p.ID,
			Name:        p.Name,
			Color:       p.Color,
			MemberCount: 1 + len(p.Members),
			IsShared:    isShared,
		}
	}

	uncategorized := ProjectBreakdown{
		ID:          0,
		Name:        "Uncategorized",
		Color:       "zinc",
		MemberCount: 1,
	}

	workloadMap := make(map[int64]*AssigneeWorkload)
	overdueTasks := make([]models.Task, 0)

	for _, task := range tasks {
		if idx, ok := trendIndex[task.CreatedAt.In(now.Location()).Format("2006-01-02")]; ok {
			trend[idx].Created++
		}

		isOverdue := task.Status != models.TaskStatusDone && task.DueDate != nil && *task.DueDate < todayStr
		isDueSoon := task.Status != models.TaskStatusDone && task.DueDate != nil && *task.DueDate >= todayStr && *task.DueDate <= tomorrowStr

		if task.Status == models.TaskStatusDone {
			summary.CompletedTasks++
			if !task.UpdatedAt.Before(sevenDaysStart) {
				summary.CompletedLast7Days++
			}
			if idx, ok := trendIndex[task.UpdatedAt.In(now.Location()).Format("2006-01-02")]; ok {
				trend[idx].Completed++
			}
		} else if task.Status == models.TaskStatusInProgress {
			summary.InProgressTasks++
		}

		if isOverdue {
			summary.OverdueCount++
			overdueTasks = append(overdueTasks, task)
		}
		if isDueSoon {
			summary.DueSoonCount++
		}
		if task.Priority == models.TaskPriorityHigh && task.Status != models.TaskStatusDone {
			summary.HighPriorityOpen++
		}

		targetProj := &uncategorized
		if task.ProjectID != nil {
			if existing, ok := projectStats[*task.ProjectID]; ok {
				targetProj = existing
			}
		}
		targetProj.Total++
		switch task.Status {
		case models.TaskStatusTodo:
			targetProj.Todo++
		case models.TaskStatusInProgress:
			targetProj.InProgress++
		case models.TaskStatusDone:
			targetProj.Done++
		}
		if isOverdue {
			targetProj.Overdue++
		}

		var assigneeKey int64
		assigneeName := "Unassigned"
		var assigneePtr *int64
		if task.AssigneeID != nil {
			assigneeKey = *task.AssigneeID
			idCopy := *task.AssigneeID
			assigneePtr = &idCopy
			if task.Assignee != nil {
				assigneeName = task.Assignee.Name
			}
		}
		wl, ok := workloadMap[assigneeKey]
		if !ok {
			wl = &AssigneeWorkload{
				UserID: assigneePtr,
				Name:   assigneeName,
			}
			workloadMap[assigneeKey] = wl
		}
		wl.Total++
		switch task.Status {
		case models.TaskStatusTodo:
			wl.Todo++
		case models.TaskStatusInProgress:
			wl.InProgress++
		case models.TaskStatusDone:
			wl.Done++
		}
		if task.Priority == models.TaskPriorityHigh && task.Status != models.TaskStatusDone {
			wl.HighPriority++
		}
	}

	if summary.TotalTasks > 0 {
		summary.CompletionRate = (summary.CompletedTasks * 100) / summary.TotalTasks
	}

	for _, entry := range activities {
		if idx, ok := trendIndex[entry.CreatedAt.In(now.Location()).Format("2006-01-02")]; ok {
			trend[idx].Activities++
		}
	}

	projectBreakdown := make([]ProjectBreakdown, 0, len(projects)+1)
	for _, p := range projects {
		item := *projectStats[p.ID]
		if item.Total > 0 {
			item.CompletionRate = (item.Done * 100) / item.Total
		}
		projectBreakdown = append(projectBreakdown, item)
	}
	if uncategorized.Total > 0 {
		uncategorized.CompletionRate = (uncategorized.Done * 100) / uncategorized.Total
		projectBreakdown = append(projectBreakdown, uncategorized)
	}

	workload := make([]AssigneeWorkload, 0, len(workloadMap))
	for _, wl := range workloadMap {
		workload = append(workload, *wl)
	}
	slices.SortFunc(workload, func(a, b AssigneeWorkload) int {
		if c := cmp.Compare(b.Total, a.Total); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	if len(overdueTasks) > 8 {
		overdueTasks = overdueTasks[:8]
	}

	liveEvent := events.WorkspaceUpdated{UserID: user.ID}

	return inertia.Render("Insights/Index", inertia.Props{
		"summary":           inertia.Live(summary, liveEvent).Throttle(300 * time.Millisecond),
		"project_breakdown": inertia.Live(projectBreakdown, liveEvent).Throttle(300 * time.Millisecond),
		"assignee_workload": inertia.Live(workload, liveEvent).Throttle(300 * time.Millisecond),
		"daily_trend":       inertia.Live(trend, liveEvent).Throttle(300 * time.Millisecond),
		"overdue_tasks":     inertia.Live(overdueTasks, liveEvent).Throttle(300 * time.Millisecond),
		"activities":        inertia.Live(activities, liveEvent).Throttle(300 * time.Millisecond),
	})
}
