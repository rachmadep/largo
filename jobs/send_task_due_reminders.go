package jobs

import (
	"context"

	"app/actions"
)

type SendTaskDueReminders struct {
	UserID int64 `json:"user_id"`
}

func (SendTaskDueReminders) JobName() string {
	return "reminders.send_due_tasks"
}

func (j SendTaskDueReminders) Handle(ctx context.Context) error {
	_, err := actions.SendDueTaskReminders(ctx, j.UserID)
	return err
}
