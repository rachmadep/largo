package api

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/rules"
)

type HealthStatus struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Cache    string `json:"cache"`
	Laravel  string `json:"laravel"`
}

type TaskFilter struct {
	ProjectID string `json:"project_id"`
	LabelID   string `json:"label_id"`
	Status    string `json:"status"`
	Priority  string `json:"priority"`
	Search    string `json:"search"`
	DueFrom   string `json:"due_from"`
	DueTo     string `json:"due_to"`
}

type StoreProjectInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Color       string  `json:"color"`

	userID int64
}

func (f *StoreProjectInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(100), model.Unique[models.Project]().Where("user_id", f.userID)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Color, rule.In(models.ProjectColors...)),
	)
}

type UpdateProjectInput struct {
	Name        validation.Sometimes[string]  `json:"name"`
	Description validation.Sometimes[*string] `json:"description"`
	Color       validation.Sometimes[string]  `json:"color"`

	ownerID int64
	project *models.Project
}

func (f *UpdateProjectInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(100), model.Unique[models.Project]().Where("user_id", f.ownerID).Ignore(f.project)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Color, rule.Required, rule.In(models.ProjectColors...)),
	)
}

type StoreTaskInput struct {
	ProjectID   *int64  `json:"project_id"`
	AssigneeID  *int64  `json:"assignee_id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	LabelIDs    []int64 `json:"label_ids"`

	userID int64
}

func (f *StoreTaskInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProjectID, rules.AccessibleProject(f.userID, &f.ProjectID)),
		rule.Field(&f.AssigneeID, rules.ProjectAssignee(f.userID, func() *int64 { return f.ProjectID }, &f.AssigneeID)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.LabelIDs, rule.Max(15), rules.ProjectLabels(func() *int64 { return f.ProjectID }, &f.LabelIDs)),
	)
}

type UpdateTaskInput struct {
	ProjectID   validation.Sometimes[*int64]  `json:"project_id"`
	AssigneeID  validation.Sometimes[*int64]  `json:"assignee_id"`
	Title       validation.Sometimes[string]  `json:"title"`
	Description validation.Sometimes[*string] `json:"description"`
	Status      validation.Sometimes[string]  `json:"status"`
	Priority    validation.Sometimes[string]  `json:"priority"`
	DueDate     validation.Sometimes[*string] `json:"due_date"`
	LabelIDs    validation.Sometimes[[]int64] `json:"label_ids"`

	userID           int64
	taskOwnerID      int64
	currentProjectID *int64
}

func (f *UpdateTaskInput) Rules() validation.Rules {
	targetProject := func() *int64 {
		if f.ProjectID.Present {
			return f.ProjectID.Value
		}
		return f.currentProjectID
	}

	return validation.For(f,
		rule.Field(&f.ProjectID, rules.AccessibleProject(f.userID, &f.ProjectID.Value)),
		rule.Field(&f.AssigneeID, rules.ProjectAssignee(
			f.taskOwnerID,
			targetProject,
			&f.AssigneeID.Value,
		)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
		rule.Field(&f.LabelIDs, rule.Max(15), rules.ProjectLabels(targetProject, &f.LabelIDs.Value)),
	)
}

func Health(r *web.Request) *web.Response {
	res := HealthStatus{
		Status:   "ok",
		Database: "ok",
		Cache:    "ok",
		Laravel:  laravel.Version,
	}
	statusCode := http.StatusOK

	var one int
	if err := db.From(r).QueryRowContext(r, "SELECT 1").Scan(&one); err != nil || one != 1 {
		res.Database = "error"
		res.Status = "degraded"
		statusCode = http.StatusServiceUnavailable
	}

	if err := cache.Put(r, "health:ping", "ok", 5*time.Second); err != nil {
		res.Cache = "error"
		res.Status = "degraded"
		statusCode = http.StatusServiceUnavailable
	} else if val, ok, err := cache.Get[string](r, "health:ping"); err != nil || !ok || val != "ok" {
		res.Cache = "error"
		res.Status = "degraded"
		statusCode = http.StatusServiceUnavailable
	}

	return web.JSON(res).WithStatus(statusCode)
}

func Me(r *web.Request) *web.Response {
	return web.JSON(models.CurrentUser(r))
}

func Insights(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	payload, err := actions.CachedInsights(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payload)
}

func ProjectsIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	accessibleIDs, err := models.AccessibleProjectIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	if len(accessibleIDs) == 0 {
		empty := pagination.New([]models.Project{}, 0, r.Page(15))
		return web.JSON(empty)
	}

	projects, err := model.Query[models.Project]().
		WhereIn("id", accessibleIDs).
		With("user").
		WithWhere("labels", func(q *model.Builder[models.Label]) *model.Builder[models.Label] {
			return q.OrderBy("name").OrderBy("id")
		}).
		WithCount("tasks").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(projects.WithQueryString())
}

func ProjectsShow(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &project, "user", "members.user", "labels"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(project)
}

func ProjectsStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := StoreProjectInput{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	color := form.Color
	if color == "" {
		color = "indigo"
	}

	project := models.Project{
		UserID:      user.ID,
		Name:        form.Name,
		Description: form.Description,
		Color:       color,
	}
	if err := model.Create(r, &project); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    &projectID,
		Action:       "project.created",
		SubjectType:  "project",
		SubjectTitle: project.Name,
	}); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(broadcast.ToOthers(r), events.WorkspaceUpdated{
		UserID: user.ID,
		Entity: "project",
		Action: "created",
	}); err != nil {
		return web.Fail(err)
	}

	return web.Created(project)
}

func ProjectsUpdate(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form := UpdateProjectInput{
		ownerID: project.UserID,
		project: &project,
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &project, db.Values{
		"name":        form.Name,
		"description": form.Description,
		"color":       form.Color,
	}); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		ProjectID:    &projectID,
		Action:       "project.updated",
		SubjectType:  "project",
		SubjectTitle: project.Name,
	}); err != nil {
		return web.Fail(err)
	}

	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) == 0 {
		participants = []int64{models.CurrentUser(r).ID}
	}
	if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project", "updated"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(project)
}

func ProjectsDestroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteProject(&project)); err != nil {
		return web.Fail(err)
	}

	projectTitle := project.Name
	participants, _ := models.ProjectParticipantIDs(r, project.ID)
	if len(participants) == 0 {
		participants = []int64{models.CurrentUser(r).ID}
	}

	if err := model.Delete(r, &project); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		Action:       "project.deleted",
		SubjectType:  "project",
		SubjectTitle: projectTitle,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastWorkspaceSync(broadcast.ToOthers(r), participants, "project", "deleted"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func TasksIndex(r *web.Request) *web.Response {
	filters, err := r.Query[TaskFilter]()
	if err != nil {
		return web.Fail(err)
	}

	if !slices.Contains([]string{models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone}, filters.Status) {
		filters.Status = ""
	}
	if !slices.Contains([]string{models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh}, filters.Priority) {
		filters.Priority = ""
	}

	user := models.CurrentUser(r)
	accessibleIDs, err := models.AccessibleProjectIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		query = query.WhereEq("user_id", user.ID)
	} else {
		query = query.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", user.ID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	if filters.ProjectID == "none" {
		query = query.WhereEq("user_id", user.ID).WhereNull("project_id")
	} else if filters.ProjectID != "" {
		if pid, parseErr := strconv.ParseInt(filters.ProjectID, 10, 64); parseErr == nil && pid > 0 {
			query = query.WhereEq("project_id", pid)
		}
	}

	query = query.
		WhereEqIf(filters.Status != "", "status", filters.Status).
		WhereEqIf(filters.Priority != "", "priority", filters.Priority)
	if filters.DueFrom != "" {
		query = query.WhereGe("due_date", filters.DueFrom)
	}
	if filters.DueTo != "" {
		query = query.WhereLe("due_date", filters.DueTo)
	}

	if filters.Search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereContains("title", filters.Search).
				OrWhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
					return q.WhereContains("description", filters.Search)
				})
		})
	}

	if filters.LabelID != "" {
		if lid, parseErr := strconv.ParseInt(filters.LabelID, 10, 64); parseErr == nil && lid > 0 {
			labeledIDs, err := db.Table("label_task").WhereEq("label_id", lid).Pluck[int64](r, "task_id")
			if err != nil {
				return web.Fail(err)
			}
			if len(labeledIDs) == 0 {
				return web.JSON(pagination.New([]models.Task{}, 0, r.Page(20)))
			}
			query = query.WhereIn("id", labeledIDs)
		}
	}

	tasks, err := query.
		With("project", "assignee").
		WithWhere("labels", func(q *model.Builder[models.Label]) *model.Builder[models.Label] {
			return q.OrderBy("name").OrderBy("id")
		}).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tasks.WithQueryString())
}

func TasksShow(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTask(&task)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &task, "project", "assignee", "labels", "subtasks", "comments.user", "attachments"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(task)
}

func TasksStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form := StoreTaskInput{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	status := form.Status
	if status == "" {
		status = models.TaskStatusTodo
	}
	priority := form.Priority
	if priority == "" {
		priority = models.TaskPriorityMedium
	}

	task := models.Task{
		UserID:      user.ID,
		ProjectID:   form.ProjectID,
		AssigneeID:  form.AssigneeID,
		Title:       form.Title,
		Description: form.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     form.DueDate,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	if len(form.LabelIDs) > 0 {
		if _, err := model.Sync(r, &task, "labels", form.LabelIDs); err != nil {
			return web.Fail(err)
		}
	}

	if form.AssigneeID != nil && *form.AssigneeID != user.ID {
		if err := actions.NotifyTaskAssignee(r, *form.AssigneeID, user.Name, &task); err != nil {
			return web.Fail(err)
		}
	}

	taskID := task.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &taskID,
		Action:       "task.created",
		SubjectType:  "task",
		SubjectTitle: task.Title,
		Details:      fmt.Sprintf("Created via API in %s (%s priority)", task.Status, task.Priority),
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), user.ID, task.ProjectID, "task", "created"); err != nil {
		return web.Fail(err)
	}

	_ = model.Load(r, &task, "project", "assignee", "labels")

	return web.Created(task)
}

func TasksUpdate(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	currentUser := models.CurrentUser(r)
	oldStatus := task.Status
	oldProjectID := task.ProjectID
	oldAssigneeID := task.AssigneeID

	form := UpdateTaskInput{
		userID:           currentUser.ID,
		taskOwnerID:      task.UserID,
		currentProjectID: task.ProjectID,
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"project_id":  form.ProjectID,
		"assignee_id": form.AssigneeID,
		"title":       form.Title,
		"description": form.Description,
		"status":      form.Status,
		"priority":    form.Priority,
		"due_date":    form.DueDate,
	}); err != nil {
		return web.Fail(err)
	}

	projectChanged := (oldProjectID == nil && task.ProjectID != nil) ||
		(oldProjectID != nil && task.ProjectID == nil) ||
		(oldProjectID != nil && task.ProjectID != nil && *oldProjectID != *task.ProjectID)
	if form.LabelIDs.Present {
		if _, err := model.Sync(r, &task, "labels", form.LabelIDs.Value); err != nil {
			return web.Fail(err)
		}
	} else if projectChanged {
		if _, err := model.Sync(r, &task, "labels", []int64{}); err != nil {
			return web.Fail(err)
		}
	}

	if form.AssigneeID.Present && form.AssigneeID.Value != nil {
		newAssigneeID := *form.AssigneeID.Value
		changed := oldAssigneeID == nil || *oldAssigneeID != newAssigneeID
		if changed && newAssigneeID != currentUser.ID {
			if err := actions.NotifyTaskAssignee(r, newAssigneeID, currentUser.Name, &task); err != nil {
				return web.Fail(err)
			}
		}
	}

	activityAction := "task.updated"
	activityDetails := "Updated via API"
	if oldStatus != models.TaskStatusDone && task.Status == models.TaskStatusDone {
		activityAction = "task.completed"
		activityDetails = "Marked as done via API"
	} else if oldStatus != task.Status {
		activityDetails = fmt.Sprintf("Moved from %s to %s via API", oldStatus, task.Status)
	}
	taskID := task.ID
	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       currentUser.ID,
		ProjectID:    task.ProjectID,
		TaskID:       &taskID,
		Action:       activityAction,
		SubjectType:  "task",
		SubjectTitle: task.Title,
		Details:      activityDetails,
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, task.ProjectID, "task", "updated"); err != nil {
		return web.Fail(err)
	}
	if oldProjectID != nil && (task.ProjectID == nil || *oldProjectID != *task.ProjectID) {
		if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), task.UserID, oldProjectID, "task", "updated"); err != nil {
			return web.Fail(err)
		}
	}

	_ = model.Load(r, &task, "project", "assignee", "labels")

	return web.JSON(task)
}

func TasksDestroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}

	taskAttachments, err := model.Query[models.Attachment]().WhereEq("task_id", task.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	projectID := task.ProjectID
	ownerID := task.UserID
	taskTitle := task.Title

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	for _, att := range taskAttachments {
		_ = storage.Delete(r, att.Path)
	}

	if err := event.Dispatch(r, events.ActivityRecorded{
		UserID:       models.CurrentUser(r).ID,
		ProjectID:    projectID,
		Action:       "task.deleted",
		SubjectType:  "task",
		SubjectTitle: taskTitle,
		Details:      "Deleted via API",
	}); err != nil {
		return web.Fail(err)
	}

	if err := actions.BroadcastTaskSync(broadcast.ToOthers(r), ownerID, projectID, "task", "deleted"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
