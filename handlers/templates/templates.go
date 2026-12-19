package templates

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/rules"
)

type TemplateItem struct {
	ID             int64                     `json:"id"`
	Kind           string                    `json:"kind"`
	Name           string                    `json:"name"`
	Description    *string                   `json:"description"`
	Color          string                    `json:"color"`
	Priority       string                    `json:"priority"`
	RecurrenceRule *string                   `json:"recurrence_rule"`
	Subtasks       []string                  `json:"subtasks"`
	Tasks          []models.TemplateTaskSpec `json:"tasks"`
	CreatedAt      time.Time                 `json:"created_at"`
}

type StoreTemplateForm struct {
	Kind           string                    `json:"kind"`
	Name           string                    `json:"name"`
	Description    *string                   `json:"description"`
	Color          string                    `json:"color"`
	Priority       string                    `json:"priority"`
	RecurrenceRule *string                   `json:"recurrence_rule"`
	Subtasks       []string                  `json:"subtasks"`
	Tasks          []models.TemplateTaskSpec `json:"tasks"`
}

func (f *StoreTemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.TemplateKindTask, models.TemplateKindProject)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Color, rule.In(models.ProjectColors...)),
		rule.Field(&f.Priority, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.RecurrenceRule, rule.In(models.RecurrenceDaily, models.RecurrenceWeekly, models.RecurrenceMonthly)),
	)
}

type ApplyTemplateForm struct {
	ProjectID *int64  `json:"project_id"`
	Name      *string `json:"name"`
	DueDate   *string `json:"due_date"`

	userID int64
}

func (f *ApplyTemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProjectID, rules.AccessibleProject(f.userID, &f.ProjectID)),
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	raw, err := model.Query[models.Template]().
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := make([]TemplateItem, 0, len(raw))
	for _, t := range raw {
		payload := t.ParsePayload()
		subtasks := payload.Subtasks
		if subtasks == nil {
			subtasks = []string{}
		}
		tasks := payload.Tasks
		if tasks == nil {
			tasks = []models.TemplateTaskSpec{}
		}
		items = append(items, TemplateItem{
			ID:             t.ID,
			Kind:           t.Kind,
			Name:           t.Name,
			Description:    t.Description,
			Color:          t.Color,
			Priority:       t.Priority,
			RecurrenceRule: t.RecurrenceRule,
			Subtasks:       subtasks,
			Tasks:          tasks,
			CreatedAt:      t.CreatedAt,
		})
	}

	projectIDs, err := models.AccessibleProjectIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	projects := []models.Project{}
	if len(projectIDs) > 0 {
		projects, err = model.Query[models.Project]().
			WhereIn("id", projectIDs).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Templates/Index", inertia.Props{
		"templates": items,
		"projects":  projects,
		"colors":    models.ProjectColors,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[StoreTemplateForm]()
	if err != nil {
		return web.Fail(err)
	}

	color := form.Color
	if color == "" {
		color = "indigo"
	}
	priority := form.Priority
	if priority == "" {
		priority = models.TaskPriorityMedium
	}

	cleanSubtasks := make([]string, 0, len(form.Subtasks))
	for _, s := range form.Subtasks {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			cleanSubtasks = append(cleanSubtasks, trimmed)
		}
	}

	cleanTasks := make([]models.TemplateTaskSpec, 0, len(form.Tasks))
	for _, ts := range form.Tasks {
		title := strings.TrimSpace(ts.Title)
		if title == "" {
			continue
		}
		prio := ts.Priority
		if prio == "" {
			prio = models.TaskPriorityMedium
		}
		cleanSubs := make([]string, 0, len(ts.Subtasks))
		for _, sub := range ts.Subtasks {
			if st := strings.TrimSpace(sub); st != "" {
				cleanSubs = append(cleanSubs, st)
			}
		}
		cleanTasks = append(cleanTasks, models.TemplateTaskSpec{
			Title:       title,
			Description: strings.TrimSpace(ts.Description),
			Priority:    prio,
			Subtasks:    cleanSubs,
		})
	}

	payloadBytes, err := json.Marshal(models.TemplatePayload{
		Subtasks: cleanSubtasks,
		Tasks:    cleanTasks,
	})
	if err != nil {
		return web.Fail(err)
	}

	tpl := models.Template{
		UserID:         user.ID,
		Kind:           form.Kind,
		Name:           strings.TrimSpace(form.Name),
		Description:    form.Description,
		Color:          color,
		Priority:       priority,
		RecurrenceRule: form.RecurrenceRule,
		PayloadJSON:    string(payloadBytes),
	}
	if err := model.Create(r, &tpl); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Template saved.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	tpl, err := model.FromRoute[models.Template](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageTemplate(&tpl)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &tpl); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Template deleted.")
	return web.Back()
}

func Apply(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tpl, err := model.FromRoute[models.Template](r, "template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageTemplate(&tpl)); err != nil {
		return web.Fail(err)
	}

	form := ApplyTemplateForm{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	payload := tpl.ParsePayload()
	name := tpl.Name
	if form.Name != nil && strings.TrimSpace(*form.Name) != "" {
		name = strings.TrimSpace(*form.Name)
	}

	if tpl.Kind == models.TemplateKindTask {
		var nextRecurrence *string
		if tpl.RecurrenceRule != nil && *tpl.RecurrenceRule != "" {
			base := date.Now(r).Format("2006-01-02")
			if form.DueDate != nil && *form.DueDate != "" {
				base = *form.DueDate
			}
			next := models.ComputeNextRecurrenceDate(base, *tpl.RecurrenceRule, 1)
			if next != "" {
				nextRecurrence = &next
			}
		}

		task := models.Task{
			UserID:             user.ID,
			ProjectID:          form.ProjectID,
			Title:              name,
			Description:        tpl.Description,
			Status:             models.TaskStatusTodo,
			Priority:           tpl.Priority,
			DueDate:            form.DueDate,
			RecurrenceRule:     tpl.RecurrenceRule,
			RecurrenceInterval: 1,
			NextRecurrenceAt:   nextRecurrence,
		}
		if err := model.Create(r, &task); err != nil {
			return web.Fail(err)
		}
		for _, subTitle := range payload.Subtasks {
			sub := models.Subtask{TaskID: task.ID, Title: subTitle}
			if err := model.Create(r, &sub); err != nil {
				return web.Fail(err)
			}
		}
		tid := task.ID
		_ = event.Dispatch(r, events.ActivityRecorded{
			UserID:       user.ID,
			ProjectID:    task.ProjectID,
			TaskID:       &tid,
			Action:       "task.created",
			SubjectType:  "task",
			SubjectTitle: task.Title,
			Details:      fmt.Sprintf("Created from template %q", tpl.Name),
		})
		_ = actions.BroadcastTaskSync(r, user.ID, task.ProjectID, "task", "created")
		inertia.Flash(r, "toast", fmt.Sprintf("Task \"%s\" created from template.", task.Title))
		return web.Redirect(fmt.Sprintf("/dashboard?task=%d", task.ID))
	}

	// Project template: append timestamp suffix if name already exists for this user.
	projectName := name
	exists, err := model.Query[models.Project]().
		WhereEq("user_id", user.ID).
		WhereEq("name", projectName).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		projectName = fmt.Sprintf("%s (%s)", name, date.Now(r).Format("Jan 2 15:04"))
	}

	project := models.Project{
		UserID:      user.ID,
		Name:        projectName,
		Description: tpl.Description,
		Color:       tpl.Color,
	}
	if err := model.Create(r, &project); err != nil {
		return web.Fail(err)
	}

	for _, ts := range payload.Tasks {
		var desc *string
		if ts.Description != "" {
			d := ts.Description
			desc = &d
		}
		prio := ts.Priority
		if prio == "" {
			prio = models.TaskPriorityMedium
		}
		task := models.Task{
			UserID:      user.ID,
			ProjectID:   &project.ID,
			Title:       ts.Title,
			Description: desc,
			Status:      models.TaskStatusTodo,
			Priority:    prio,
		}
		if err := model.Create(r, &task); err != nil {
			return web.Fail(err)
		}
		for _, subTitle := range ts.Subtasks {
			sub := models.Subtask{TaskID: task.ID, Title: subTitle}
			if err := model.Create(r, &sub); err != nil {
				return web.Fail(err)
			}
		}
	}

	pid := project.ID
	_ = event.Dispatch(r, events.ActivityRecorded{
		UserID:       user.ID,
		ProjectID:    &pid,
		Action:       "project.created",
		SubjectType:  "project",
		SubjectTitle: project.Name,
		Details:      fmt.Sprintf("Scaffolded from template %q (%d tasks)", tpl.Name, len(payload.Tasks)),
	})
	_ = actions.BroadcastWorkspaceSync(r, []int64{user.ID}, "project", "created")
	inertia.Flash(r, "toast", fmt.Sprintf("Project \"%s\" created from template.", project.Name))
	return web.Redirect(fmt.Sprintf("/dashboard?project_id=%d", project.ID))
}
