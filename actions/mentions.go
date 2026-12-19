package actions

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/mails"
	"app/models"
)

var mentionPattern = regexp.MustCompile(`(?:^|[^a-zA-Z0-9._%+-])@([a-zA-Z0-9._-]+)`)

func ExtractMentionHandles(body string) []string {
	matches := mentionPattern.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(matches))
	handles := make([]string, 0, len(matches))
	for _, m := range matches {
		h := strings.ToLower(strings.TrimSpace(m[1]))
		if h != "" && !seen[h] {
			seen[h] = true
			handles = append(handles, h)
		}
	}
	return handles
}

func ExtractAndNotifyMentions(ctx context.Context, actor *models.User, task *models.Task, commentBody string) (int, error) {
	ctx, span := tracing.Start(ctx, "mentions.notify", "task.id", task.ID, "actor.id", actor.ID)
	defer span.End()

	handles := ExtractMentionHandles(commentBody)
	if len(handles) == 0 {
		return 0, nil
	}

	var candidateIDs []int64
	if task.ProjectID != nil {
		ids, err := models.ProjectParticipantIDs(ctx, *task.ProjectID)
		if err != nil {
			return 0, err
		}
		candidateIDs = ids
	} else {
		candidateIDs = []int64{task.UserID}
	}

	if len(candidateIDs) == 0 {
		return 0, nil
	}

	candidates, err := model.Query[models.User]().WhereIn("id", candidateIDs).Get(ctx)
	if err != nil {
		return 0, err
	}

	handleSet := make(map[string]bool, len(handles))
	for _, h := range handles {
		handleSet[h] = true
	}

	appURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	if appURL == "" {
		appURL = "http://127.0.0.1:8000"
	}
	actionURL := fmt.Sprintf("/dashboard?task=%d", task.ID)
	taskURL := appURL + actionURL

	excerpt := strings.TrimSpace(commentBody)
	if len(excerpt) > 180 {
		excerpt = excerpt[:180] + "..."
	}

	notifiedIDs := make([]int64, 0, len(candidates))
	for _, candidate := range candidates {
		if candidate.ID == actor.ID {
			continue
		}
		if !userMatchesAnyHandle(candidate, handleSet) {
			continue
		}

		tid := task.ID
		urlCopy := actionURL
		notif := models.Notification{
			UserID:    candidate.ID,
			TaskID:    &tid,
			Kind:      models.NotificationKindCommentMention,
			Title:     fmt.Sprintf("%s mentioned you", actor.Name),
			Body:      fmt.Sprintf("On \"%s\": %s", task.Title, excerpt),
			ActionURL: &urlCopy,
		}
		if err := model.Create(ctx, &notif); err != nil {
			return len(notifiedIDs), err
		}

		if err := mail.To(candidate).Send(ctx, mails.CommentMention{
			MentionerName: actor.Name,
			TaskTitle:     task.Title,
			CommentBody:   excerpt,
			TaskURL:       taskURL,
		}); err != nil {
			return len(notifiedIDs), err
		}

		notifiedIDs = append(notifiedIDs, candidate.ID)
	}

	if len(notifiedIDs) > 0 {
		if err := BroadcastWorkspaceSync(ctx, notifiedIDs, "notification", "created"); err != nil {
			return len(notifiedIDs), err
		}
	}

	return len(notifiedIDs), nil
}

func userMatchesAnyHandle(user models.User, handles map[string]bool) bool {
	emailLower := strings.ToLower(user.Email)
	local, _, _ := strings.Cut(emailLower, "@")
	if handles[emailLower] || handles[local] {
		return true
	}

	slug := strings.ToLower(strings.TrimSpace(user.Name))
	slugDot := strings.ReplaceAll(slug, " ", ".")
	slugDash := strings.ReplaceAll(slug, " ", "-")
	slugFlat := strings.ReplaceAll(slug, " ", "")
	if handles[slugDot] || handles[slugDash] || handles[slugFlat] {
		return true
	}

	first, _, _ := strings.Cut(slug, " ")
	if first != "" && handles[first] {
		return true
	}

	return false
}
