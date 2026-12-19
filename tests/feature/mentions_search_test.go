package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestCommentMentionsNotifyCollaboratorsAndIgnoreOutsiders(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	owner := client.Create(factories.User, func(u *models.User) {
		u.Name = "Alice Owner"
		u.Email = "alice.owner@example.com"
	})
	member := client.Create(factories.User, func(u *models.User) {
		u.Name = "Budi Santoso"
		u.Email = "budi.santoso@example.com"
	})
	outsider := client.Create(factories.User, func(u *models.User) {
		u.Name = "Eve Outsider"
		u.Email = "eve.outsider@example.com"
	})

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Mentions Board"
	})
	membership := models.ProjectMember{
		ProjectID: project.ID,
		UserID:    member.ID,
		Role:      models.ProjectRoleMember,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	task := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Review OAuth Spec"
	})

	client.ActingAs(&owner).
		From("/dashboard").
		Post(fmt.Sprintf("/tasks/%d/comments", task.ID), url.Values{
			"body": {"Hey @budi.santoso and @alice.owner and @eve.outsider please check **PR #42**!"},
		}).
		AssertRedirect("/dashboard")

	// Collaborator gets notification + email.
	client.AssertDatabaseHas("notifications", map[string]any{
		"user_id": member.ID,
		"task_id": task.ID,
		"kind":    models.NotificationKindCommentMention,
	})
	emails.AssertSent(func(m mails.CommentMention, email *mail.Email) bool {
		return email.HasTo(member.Email) && m.MentionerName == owner.Name
	})

	// Self-mention and outsider must NOT receive notifications.
	client.AssertDatabaseMissing("notifications", map[string]any{
		"user_id": owner.ID,
		"kind":    models.NotificationKindCommentMention,
	})
	client.AssertDatabaseMissing("notifications", map[string]any{
		"user_id": outsider.ID,
		"kind":    models.NotificationKindCommentMention,
	})
}

func TestFullTextSearchMatchesProjectsTasksAndCommentsWithIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	projDesc := "Quarterly observability rollout strategy"
	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Platform Ops"
		p.Description = &projDesc
	})

	taskDesc := "Configure OpenTelemetry collector pipeline for production"
	task := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Telemetry Setup"
		tk.Description = &taskDesc
	})

	commentTask := client.Create(factories.Task.For(owner, "user"), func(tk *models.Task) {
		tk.ProjectID = &project.ID
		tk.Title = "Follow-up Task"
	})
	comment := models.Comment{
		TaskID: commentTask.ID,
		UserID: owner.ID,
		Body:   "Remember to verify quantumflux benchmark latency before release.",
	}
	if err := model.Create(client.Context(), &comment); err != nil {
		t.Fatal(err)
	}

	// Unrelated user's secret task must never leak.
	otherDesc := "Secret quantumflux credentials rotation"
	client.Create(factories.Task.For(other, "user"), func(tk *models.Task) {
		tk.Title = "Private Other Task"
		tk.Description = &otherDesc
	})

	// Matches task description via full-text search.
	resDesc := client.ActingAs(&owner).Get("/search?q=opentelemetry").AssertOK()
	var payloadDesc struct {
		Projects []models.Project `json:"projects"`
		Tasks    []models.Task    `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(resDesc.Body), &payloadDesc); err != nil {
		t.Fatal(err)
	}
	if len(payloadDesc.Tasks) != 1 || payloadDesc.Tasks[0].ID != task.ID {
		t.Fatalf("expected task %d from description full-text search, got %+v", task.ID, payloadDesc.Tasks)
	}

	// Matches task via comment body full-text search while isolating other user's task.
	resComment := client.ActingAs(&owner).Get("/search?q=quantumflux").AssertOK()
	var payloadComment struct {
		Tasks []models.Task `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(resComment.Body), &payloadComment); err != nil {
		t.Fatal(err)
	}
	if len(payloadComment.Tasks) != 1 || payloadComment.Tasks[0].ID != commentTask.ID {
		t.Fatalf("expected only comment task %d, got %+v", commentTask.ID, payloadComment.Tasks)
	}
}
