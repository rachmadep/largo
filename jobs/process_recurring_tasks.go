package jobs

import (
	"context"

	"app/actions"
)

type ProcessRecurringTasks struct{}

func (ProcessRecurringTasks) Handle(ctx context.Context) error {
	_, err := actions.ProcessDueRecurringTasks(ctx)
	return err
}
