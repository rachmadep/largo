package workflows

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/workflow"

	"app/actions"
	"app/events"
	"app/models"
)

type ExportTaskRow struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Priority    string   `json:"priority"`
	Project     string   `json:"project"`
	Assignee    string   `json:"assignee"`
	DueDate     string   `json:"due_date"`
	Labels      []string `json:"labels"`
	SubtaskDone int      `json:"subtask_done"`
	SubtaskAll  int      `json:"subtask_total"`
}

type ExportSnapshot struct {
	Format string          `json:"format"`
	Tasks  []ExportTaskRow `json:"tasks"`
}

type StoredExport struct {
	FilePath  string `json:"file_path"`
	FileName  string `json:"file_name"`
	TaskCount int    `json:"task_count"`
}

type ExportWorkspace struct {
	ExportID  int64  `json:"export_id"`
	UserID    int64  `json:"user_id"`
	ProjectID *int64 `json:"project_id"`
	Format    string `json:"format"`
}

func (ExportWorkspace) WorkflowName() string {
	return "workspace.export"
}

func (w ExportWorkspace) Handle(run *workflow.Run) (StoredExport, error) {
	if err := run.Do("mark processing", w.markProcessing); err != nil {
		return StoredExport{}, err
	}
	run.SetAttribute("stage", "gathering")

	snapshot, err := run.Step("gather workspace data", w.gatherData)
	if err != nil {
		return StoredExport{}, err
	}
	run.SetAttribute("stage", "rendering")

	stored, err := run.Step("render and store file", w.renderAndStore(snapshot))
	if err != nil {
		return StoredExport{}, err
	}
	run.SetAttribute("stage", "finalizing")

	if err := run.Do("finalize export and notify", w.finalizeExport(stored)); err != nil {
		return StoredExport{}, err
	}
	run.SetAttribute("stage", "completed")

	return stored, nil
}

func (w ExportWorkspace) markProcessing(ctx context.Context) error {
	exp, err := model.Find[models.WorkspaceExport](ctx, w.ExportID)
	if err != nil {
		return err
	}

	return model.Update(ctx, &exp, db.Values{
		"status": models.ExportStatusProcessing,
	})
}

func (w ExportWorkspace) gatherData(ctx context.Context) (ExportSnapshot, error) {
	accessibleIDs, err := models.AccessibleProjectIDs(ctx, w.UserID)
	if err != nil {
		return ExportSnapshot{}, err
	}

	query := model.Query[models.Task]()
	if len(accessibleIDs) == 0 {
		query = query.WhereEq("user_id", w.UserID)
	} else {
		query = query.WhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
			return g.WhereEq("user_id", w.UserID).
				OrWhereGroup(func(g *model.Builder[models.Task]) *model.Builder[models.Task] {
					return g.WhereIn("project_id", accessibleIDs)
				})
		})
	}

	if w.ProjectID != nil {
		query = query.WhereEq("project_id", *w.ProjectID)
	}

	tasks, err := query.
		With("project", "assignee", "labels", "subtasks").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return ExportSnapshot{}, err
	}

	rows := make([]ExportTaskRow, 0, len(tasks))
	for _, tk := range tasks {
		projName := "Uncategorized"
		if tk.Project != nil {
			projName = tk.Project.Name
		}
		assigneeName := "Unassigned"
		if tk.Assignee != nil {
			assigneeName = tk.Assignee.Name
		}
		due := ""
		if tk.DueDate != nil {
			due = *tk.DueDate
		}
		labels := make([]string, 0, len(tk.Labels))
		for _, lbl := range tk.Labels {
			labels = append(labels, lbl.Name)
		}
		doneSub := 0
		for _, st := range tk.Subtasks {
			if st.Completed {
				doneSub++
			}
		}
		rows = append(rows, ExportTaskRow{
			ID:          tk.ID,
			Title:       tk.Title,
			Status:      tk.Status,
			Priority:    tk.Priority,
			Project:     projName,
			Assignee:    assigneeName,
			DueDate:     due,
			Labels:      labels,
			SubtaskDone: doneSub,
			SubtaskAll:  len(tk.Subtasks),
		})
	}

	return ExportSnapshot{
		Format: w.Format,
		Tasks:  rows,
	}, nil
}

func (w ExportWorkspace) renderAndStore(snapshot ExportSnapshot) func(context.Context) (StoredExport, error) {
	return func(ctx context.Context) (StoredExport, error) {
		now := date.Now(ctx)
		ext := "csv"
		if snapshot.Format == models.ExportFormatJSON {
			ext = "json"
		}
		fileName := fmt.Sprintf("largo-export-%d-%s.%s", w.ExportID, now.Format("20060102-150405"), ext)
		filePath := fmt.Sprintf("exports/user-%d/%s", w.UserID, fileName)

		var payload []byte
		if ext == "json" {
			data, err := json.MarshalIndent(map[string]any{
				"exported_at": now.Format("2006-01-02T15:04:05Z07:00"),
				"task_count":  len(snapshot.Tasks),
				"tasks":       snapshot.Tasks,
			}, "", "  ")
			if err != nil {
				return StoredExport{}, err
			}
			payload = data
		} else {
			var buf bytes.Buffer
			writer := csv.NewWriter(&buf)
			_ = writer.Write([]string{"ID", "Title", "Status", "Priority", "Project", "Assignee", "Due Date", "Labels", "Subtasks"})
			for _, row := range snapshot.Tasks {
				_ = writer.Write([]string{
					strconv.FormatInt(row.ID, 10),
					row.Title,
					row.Status,
					row.Priority,
					row.Project,
					row.Assignee,
					row.DueDate,
					strings.Join(row.Labels, "; "),
					fmt.Sprintf("%d/%d", row.SubtaskDone, row.SubtaskAll),
				})
			}
			writer.Flush()
			if err := writer.Error(); err != nil {
				return StoredExport{}, err
			}
			payload = buf.Bytes()
		}

		if err := storage.Put(ctx, filePath, payload); err != nil {
			return StoredExport{}, err
		}

		return StoredExport{
			FilePath:  filePath,
			FileName:  fileName,
			TaskCount: len(snapshot.Tasks),
		}, nil
	}
}

func (w ExportWorkspace) finalizeExport(stored StoredExport) func(context.Context) error {
	return func(ctx context.Context) error {
		exp, err := model.Find[models.WorkspaceExport](ctx, w.ExportID)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		if err := model.Update(ctx, &exp, db.Values{
			"status":       models.ExportStatusCompleted,
			"file_path":    stored.FilePath,
			"file_name":    stored.FileName,
			"task_count":   stored.TaskCount,
			"completed_at": now,
		}); err != nil {
			return err
		}

		actionURL := "/automations"
		notif := models.Notification{
			UserID:    w.UserID,
			Kind:      models.NotificationKindExportReady,
			Title:     fmt.Sprintf("Workspace export ready (%s)", strings.ToUpper(w.Format)),
			Body:      fmt.Sprintf("Exported %d tasks to %s.", stored.TaskCount, stored.FileName),
			ActionURL: &actionURL,
		}
		if err := model.Create(ctx, &notif); err != nil {
			return err
		}

		if err := event.Dispatch(ctx, events.ActivityRecorded{
			UserID:       w.UserID,
			ProjectID:    w.ProjectID,
			Action:       "export.completed",
			SubjectType:  "export",
			SubjectTitle: stored.FileName,
			Details:      fmt.Sprintf("Exported %d tasks (%s)", stored.TaskCount, strings.ToUpper(w.Format)),
		}); err != nil {
			return err
		}

		return actions.BroadcastWorkspaceSync(broadcast.ToOthers(ctx), []int64{w.UserID}, "export", "completed")
	}
}

func (w ExportWorkspace) Failed(ctx context.Context, err error) error {
	exp, findErr := model.Find[models.WorkspaceExport](ctx, w.ExportID)
	if findErr != nil {
		return nil
	}

	msg := err.Error()
	return model.Update(ctx, &exp, db.Values{
		"status":        models.ExportStatusFailed,
		"error_message": msg,
	})
}
