package exports

import (
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/models"
	"app/rules"
	"app/workflows"
)

type StoreExport struct {
	Format    string `json:"format"`
	ProjectID *int64 `json:"project_id"`

	userID int64
}

func (f *StoreExport) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Format, rule.Required, rule.In(models.ExportFormatCSV, models.ExportFormatJSON)),
		rule.Field(&f.ProjectID, rules.AccessibleProject(f.userID, &f.ProjectID)),
	)
}

func CreateExportRun(r *web.Request) (*models.WorkspaceExport, error) {
	user := models.CurrentUser(r)

	form := StoreExport{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return nil, err
	}

	exp := models.WorkspaceExport{
		UserID:    user.ID,
		ProjectID: form.ProjectID,
		Format:    form.Format,
		Status:    models.ExportStatusQueued,
	}
	if err := model.Create(r, &exp); err != nil {
		return nil, err
	}

	runID, err := workflow.Attribute("user_id", strconv.FormatInt(user.ID, 10)).
		Attribute("kind", "export").
		Start(r, workflows.ExportWorkspace{
			ExportID:  exp.ID,
			UserID:    user.ID,
			ProjectID: form.ProjectID,
			Format:    form.Format,
		})
	if err != nil {
		return nil, err
	}

	runIDStr := string(runID)
	_ = model.Update(r, &exp, db.Values{"workflow_run_id": runIDStr})
	exp.WorkflowRunID = &runIDStr

	return &exp, nil
}

func Store(r *web.Request) *web.Response {
	exp, err := CreateExportRun(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Queued %s workspace export workflow.", exp.Format))

	return web.Back()
}

func StoreAPI(r *web.Request) *web.Response {
	exp, err := CreateExportRun(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(exp).WithStatus(http.StatusAccepted)
}

func Show(r *web.Request) *web.Response {
	exp, err := model.FromRoute[models.WorkspaceExport](r, "export")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewWorkspaceExport(&exp)); err != nil {
		return web.Fail(err)
	}

	if exp.Status != models.ExportStatusCompleted || exp.FilePath == nil || exp.FileName == nil {
		return web.Abort(http.StatusConflict)
	}

	return web.DiskDownload(storage.From(r), *exp.FilePath, *exp.FileName)
}
