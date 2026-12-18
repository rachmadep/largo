package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/workflow"

	"app/models"
)

func LogLoginThrottled(ctx context.Context, e auth.LoginThrottled) error {
	slog.WarnContext(ctx, "login throttled",
		"login", e.Login,
		"ip", e.IP,
		"retry_after", e.RetryAfter,
	)
	return nil
}

func LogPasswordReset(ctx context.Context, e auth.PasswordReset[models.User]) error {
	slog.InfoContext(ctx, "password reset completed",
		"user_id", e.User.ID,
		"email", e.User.Email,
	)
	return nil
}

func LogEmailVerified(ctx context.Context, e auth.EmailVerified[models.User]) error {
	slog.InfoContext(ctx, "email verified",
		"user_id", e.User.ID,
		"email", e.User.Email,
	)
	return nil
}

func LogWorkflowFailed(ctx context.Context, e workflow.RunFailed) error {
	slog.ErrorContext(ctx, "workflow run failed",
		"run_id", e.RunID,
		"error", e.Err,
	)
	return nil
}
