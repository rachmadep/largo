package tasks

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreTask struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
	)
}

type UpdateTask struct {
	Title       validation.Sometimes[string]  `json:"title"`
	Description validation.Sometimes[*string] `json:"description"`
	Status      validation.Sometimes[string]  `json:"status"`
	Priority    validation.Sometimes[string]  `json:"priority"`
	DueDate     validation.Sometimes[*string] `json:"due_date"`
}

func (f *UpdateTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.TaskStatusTodo, models.TaskStatusInProgress, models.TaskStatusDone)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.TaskPriorityLow, models.TaskPriorityMedium, models.TaskPriorityHigh)),
		rule.Field(&f.DueDate, rule.DateFormat("2006-01-02")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTask]()
	if err != nil {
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
		UserID:      models.CurrentUser(r).ID,
		Title:       form.Title,
		Description: form.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     form.DueDate,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task created.")

	return web.RedirectRoute("dashboard")
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTask]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"title":       form.Title,
		"description": form.Description,
		"status":      form.Status,
		"priority":    form.Priority,
		"due_date":    form.DueDate,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task deleted.")

	return web.Back()
}
