package rules

import (
	"context"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

func AccessibleProject(userID int64, projectIDPtr **int64) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		pid := *projectIDPtr
		if pid == nil {
			return nil
		}
		allowed, err := models.CanAccessProjectID(ctx, *pid, userID)
		if err != nil {
			return err
		}
		if !allowed {
			return field.Fail("The selected project is invalid.")
		}
		return nil
	}
}

func ProjectAssignee(fallbackOwnerID int64, getProjectID func() *int64, assigneeIDPtr **int64) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		aid := *assigneeIDPtr
		if aid == nil {
			return nil
		}

		pid := getProjectID()
		if pid == nil {
			if *aid != fallbackOwnerID {
				return field.Fail("Uncategorized tasks can only be assigned to their owner.")
			}
			return nil
		}

		participants, err := models.ProjectParticipantIDs(ctx, *pid)
		if err != nil {
			return err
		}
		if !slices.Contains(participants, *aid) {
			return field.Fail("The selected assignee is not a member of this project.")
		}
		return nil
	}
}

func ProjectLabels(getProjectID func() *int64, labelIDsPtr *[]int64) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		ids := *labelIDsPtr
		if len(ids) == 0 {
			return nil
		}

		pid := getProjectID()
		if pid == nil {
			return field.Fail("Uncategorized tasks cannot have project labels.")
		}

		unique := make([]int64, 0, len(ids))
		for _, id := range ids {
			if !slices.Contains(unique, id) {
				unique = append(unique, id)
			}
		}

		count, err := model.Query[models.Label]().
			WhereEq("project_id", *pid).
			WhereIn("id", unique).
			Count(ctx)
		if err != nil {
			return err
		}
		if int(count) != len(unique) {
			return field.Fail("One or more selected labels do not belong to the task project.")
		}
		return nil
	}
}
