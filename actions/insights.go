package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/models"
)

type DashboardStats struct {
	Total        int `json:"total"`
	Todo         int `json:"todo"`
	InProgress   int `json:"in_progress"`
	Done         int `json:"done"`
	HighPriority int `json:"high_priority"`
}

func InsightsCacheKey(userID int64) string {
	return fmt.Sprintf("insights:user:%d", userID)
}

func DashboardVersionKey(userID int64) string {
	return fmt.Sprintf("workspace:version:user:%d", userID)
}

func DashboardStatsCacheKey(userID int64, version int64, scope string) string {
	if scope == "" {
		scope = "all"
	}
	return fmt.Sprintf("dashboard:stats:user:%d:v%d:%s", userID, version, scope)
}

func CachedInsights(ctx context.Context, userID int64) (InsightsPayload, error) {
	return cache.Remember(ctx, InsightsCacheKey(userID), 5*time.Minute, func(cctx context.Context) (InsightsPayload, error) {
		return BuildInsights(cctx, userID)
	})
}

func CachedDashboardStats(ctx context.Context, userID int64, scope string, compute func(context.Context) (DashboardStats, error)) (DashboardStats, error) {
	version, ok, err := cache.Get[int64](ctx, DashboardVersionKey(userID))
	if err != nil || !ok {
		version = 0
	}
	return cache.Remember(ctx, DashboardStatsCacheKey(userID, version, scope), 5*time.Minute, compute)
}

func InvalidateWorkspaceCache(ctx context.Context, userIDs ...int64) {
	seen := make(map[int64]bool, len(userIDs))
	for _, uid := range userIDs {
		if uid <= 0 || seen[uid] {
			continue
		}
		seen[uid] = true
		_ = cache.Forget(ctx, InsightsCacheKey(uid))
		_, _ = cache.IncrementOrAdd(ctx, DashboardVersionKey(uid), 1, 24*time.Hour)
	}
}

type InsightsSummary struct {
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

type TimeByProject struct {
	ProjectID    *int64 `json:"project_id"`
	Name         string `json:"name"`
	Color        string `json:"color"`
	TotalSeconds int    `json:"total_seconds"`
	EntriesCount int    `json:"entries_count"`
}

type TimeByUser struct {
	UserID       int64  `json:"user_id"`
	Name         string `json:"name"`
	TotalSeconds int    `json:"total_seconds"`
	EntriesCount int    `json:"entries_count"`
}

type TimeSummary struct {
	TotalSeconds int             `json:"total_seconds"`
	EntriesCount int             `json:"entries_count"`
	ActiveTimers int             `json:"active_timers"`
	ByProject    []TimeByProject `json:"by_project"`
	ByUser       []TimeByUser    `json:"by_user"`
}

type InsightsPayload struct {
	Summary          InsightsSummary      `json:"summary"`
	ProjectBreakdown []ProjectBreakdown   `json:"project_breakdown"`
	AssigneeWorkload []AssigneeWorkload   `json:"assignee_workload"`
	DailyTrend       []DailyTrendPoint    `json:"daily_trend"`
	OverdueTasks     []models.Task        `json:"overdue_tasks"`
	Activities       []models.ActivityLog `json:"activities"`
	TimeSummary      TimeSummary          `json:"time_summary"`
}

func BuildInsights(ctx context.Context, userID int64) (InsightsPayload, error) {
	ctx, span := tracing.Start(ctx, "insights.build", "user.id", userID)
	defer span.End()

	now := date.Now(ctx)
	todayStr := now.Format("2006-01-02")
	tomorrowStr := now.AddDate(0, 0, 1).Format("2006-01-02")
	sevenDaysStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -6)

	accessibleIDs, err := models.AccessibleProjectIDs(ctx, userID)
	if err != nil {
		return InsightsPayload{}, err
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
			Get(ctx)
		if err != nil {
			return InsightsPayload{}, err
		}
	}

	taskQuery := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		taskQuery = taskQuery.WhereEq("user_id", userID)
	} else {
		taskQuery = taskQuery.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", userID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	tasks, err := taskQuery.
		With("project", "assignee").
		OrderBy("due_date").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return InsightsPayload{}, err
	}

	activityQuery := model.Query[models.ActivityLog]()
	if len(accessibleIDs) == 0 {
		activityQuery = activityQuery.WhereEq("user_id", userID)
	} else {
		activityQuery = activityQuery.WhereGroup(func(g *model.Builder[models.ActivityLog]) *model.Builder[models.ActivityLog] {
			return g.WhereEq("user_id", userID).
				OrWhereGroup(func(g *model.Builder[models.ActivityLog]) *model.Builder[models.ActivityLog] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	activities, err := activityQuery.
		With("user", "project").
		OrderByDesc("id").
		Limit(25).
		Get(ctx)
	if err != nil {
		return InsightsPayload{}, err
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

	summary := InsightsSummary{
		TotalTasks: len(tasks),
	}

	projectStats := make(map[int64]*ProjectBreakdown, len(projects))
	for _, p := range projects {
		isShared := p.UserID != userID || len(p.Members) > 0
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

	timeSummary := TimeSummary{
		ByProject: []TimeByProject{},
		ByUser:    []TimeByUser{},
	}
	if len(tasks) > 0 {
		taskIDs := make([]int64, 0, len(tasks))
		taskMap := make(map[int64]models.Task, len(tasks))
		for _, t := range tasks {
			taskIDs = append(taskIDs, t.ID)
			taskMap[t.ID] = t
		}
		entries, err := model.Query[models.TimeEntry]().
			WhereIn("task_id", taskIDs).
			With("user").
			Get(ctx)
		if err != nil {
			return InsightsPayload{}, err
		}
		byProj := map[int64]*TimeByProject{}
		var uncatTime *TimeByProject
		byUsr := map[int64]*TimeByUser{}
		for _, e := range entries {
			if e.EndedAt == nil {
				timeSummary.ActiveTimers++
				continue
			}
			timeSummary.TotalSeconds += e.DurationSeconds
			timeSummary.EntriesCount++
			t := taskMap[e.TaskID]
			if t.ProjectID != nil && t.Project != nil {
				bp, ok := byProj[*t.ProjectID]
				if !ok {
					pid := *t.ProjectID
					bp = &TimeByProject{ProjectID: &pid, Name: t.Project.Name, Color: t.Project.Color}
					byProj[*t.ProjectID] = bp
				}
				bp.TotalSeconds += e.DurationSeconds
				bp.EntriesCount++
			} else {
				if uncatTime == nil {
					uncatTime = &TimeByProject{Name: "Uncategorized", Color: "zinc"}
				}
				uncatTime.TotalSeconds += e.DurationSeconds
				uncatTime.EntriesCount++
			}
			bu, ok := byUsr[e.UserID]
			if !ok {
				uname := "Member"
				if e.User != nil {
					uname = e.User.Name
				}
				bu = &TimeByUser{UserID: e.UserID, Name: uname}
				byUsr[e.UserID] = bu
			}
			bu.TotalSeconds += e.DurationSeconds
			bu.EntriesCount++
		}
		for _, bp := range byProj {
			timeSummary.ByProject = append(timeSummary.ByProject, *bp)
		}
		if uncatTime != nil {
			timeSummary.ByProject = append(timeSummary.ByProject, *uncatTime)
		}
		slices.SortFunc(timeSummary.ByProject, func(a, b TimeByProject) int {
			return cmp.Compare(b.TotalSeconds, a.TotalSeconds)
		})
		for _, bu := range byUsr {
			timeSummary.ByUser = append(timeSummary.ByUser, *bu)
		}
		slices.SortFunc(timeSummary.ByUser, func(a, b TimeByUser) int {
			return cmp.Compare(b.TotalSeconds, a.TotalSeconds)
		})
	}

	return InsightsPayload{
		Summary:          summary,
		ProjectBreakdown: projectBreakdown,
		AssigneeWorkload: workload,
		DailyTrend:       trend,
		OverdueTasks:     overdueTasks,
		Activities:       activities,
		TimeSummary:      timeSummary,
	}, nil
}
