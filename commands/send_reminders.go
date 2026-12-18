package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/actions"
	"app/jobs"
)

type SendReminders struct {
	Sync bool `flag:"sync" desc:"Run reminder check immediately instead of queueing"`
}

func (*SendReminders) Name() string        { return "reminders:send" }
func (*SendReminders) Description() string { return "Dispatch due and overdue task reminders" }

func (cmd *SendReminders) Run(ctx context.Context, c *console.Console) error {
	if cmd.Sync {
		created, err := actions.SendDueTaskReminders(ctx, 0)
		if err != nil {
			return err
		}
		c.Successf("Processed due task reminders (%d new notifications).", created)
		return nil
	}

	if _, err := queue.Dispatch(ctx, jobs.SendTaskDueReminders{}); err != nil {
		return err
	}

	c.Success("Queued SendTaskDueReminders job.")
	return nil
}
