package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"
	"go.laravel.com/queue"

	"app/actions"
	"app/jobs"
)

type RecurringRun struct {
	sync bool
}

func (*RecurringRun) Name() string        { return "tasks:recurring" }
func (*RecurringRun) Description() string { return "Spawn due occurrences for recurring tasks" }

func (cmd *RecurringRun) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&cmd.sync, "sync", false, "Run immediately instead of queueing a background job")
}

func (cmd *RecurringRun) Run(ctx context.Context, c *console.Console) error {
	if cmd.sync {
		spawned, err := actions.ProcessDueRecurringTasks(ctx)
		if err != nil {
			return err
		}
		c.Successf("Processed recurring tasks (%d new occurrences).", spawned)
		return nil
	}

	if _, err := queue.Dispatch(ctx, jobs.ProcessRecurringTasks{}); err != nil {
		return err
	}
	c.Success("Queued ProcessRecurringTasks job.")
	return nil
}
