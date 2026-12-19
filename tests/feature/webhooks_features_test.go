package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/features"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestUserCanToggleFeatureFlagsAndGateWebhooks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	// Default feature flags resolve to true.
	active, err := feature.For(&user).Active(client.Context(), features.ProjectWebhooks)
	if err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("expected project_webhooks to default to active")
	}

	client.ActingAs(&user).
		Get("/webhooks").
		AssertOK()

	// Toggle project_webhooks off via HTTP.
	client.ActingAs(&user).
		From("/settings").
		PatchJSON("/settings/features/project_webhooks", map[string]any{
			"enabled": false,
		}).
		AssertRedirect("/settings")

	active, err = feature.For(&user).Active(client.Context(), features.ProjectWebhooks)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("expected project_webhooks to be disabled after toggle")
	}

	// Accessing /webhooks now returns 404.
	client.ActingAs(&user).
		Get("/webhooks").
		AssertNotFound()

	// Unknown feature returns 404.
	client.ActingAs(&user).
		PatchJSON("/settings/features/non_existent_flag", map[string]any{
			"enabled": false,
		}).
		AssertNotFound()
}

func TestProjectWebhooksAuthorizationAndDeliveryWithHMAC(t *testing.T) {
	client := tests.New(t)
	fakeQueue := queuetest.New(client)
	fakeHTTP := httpclienttest.New(client)

	owner := client.Create(factories.User)
	outsider := client.Create(factories.User)

	project := client.Create(factories.Project.For(owner), func(p *models.Project) {
		p.Name = "Webhooks Project"
	})

	// Outsider cannot create a webhook on owner's project.
	client.ActingAs(&outsider).
		PostJSON(fmt.Sprintf("/projects/%d/webhooks", project.ID), map[string]any{
			"name":   "Sneaky Hook",
			"url":    "https://hooks.example.com/largo",
			"events": []string{"task.created"},
		}).
		AssertForbidden()

	// Rejects non-HTTP(S) URLs.
	client.ActingAs(&owner).
		PostJSON(fmt.Sprintf("/projects/%d/webhooks", project.ID), map[string]any{
			"name":   "Bad Scheme",
			"url":    "ftp://hooks.example.com/largo",
			"events": []string{"task.created"},
		}).
		AssertUnprocessable().
		AssertInvalid("url")

	// Owner creates a webhook.
	client.ActingAs(&owner).
		From("/webhooks").
		PostJSON(fmt.Sprintf("/projects/%d/webhooks", project.ID), map[string]any{
			"name":   "CI Hook",
			"url":    "https://hooks.example.com/largo",
			"events": []string{"task.created"},
			"active": true,
		}).
		AssertRedirect("/webhooks")

	webhook, err := model.Query[models.Webhook]().
		WhereEq("project_id", project.ID).
		WhereEq("name", "CI Hook").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if webhook.Secret == "" {
		t.Fatal("expected generated webhook signing secret")
	}

	// Recording matching activity queues DeliverWebhook.
	pid := project.ID
	if err := event.Dispatch(client.Context(), events.ActivityRecorded{
		UserID:       owner.ID,
		ProjectID:    &pid,
		Action:       "task.created",
		SubjectType:  "task",
		SubjectTitle: "Ship Webhooks",
	}); err != nil {
		t.Fatal(err)
	}

	fakeQueue.AssertPushed(func(job queuetest.Job[jobs.DeliverWebhook]) bool {
		return job.Job.WebhookID == webhook.ID && job.Job.Event == "task.created"
	})

	// Execute delivery job directly with fake HTTP client.
	fakeHTTP.Respond("https://hooks.example.com/largo", httpclienttest.JSON(map[string]any{"ok": true}).WithStatus(200))

	job := jobs.DeliverWebhook{
		WebhookID: webhook.ID,
		Event:     "task.created",
		Payload:   map[string]any{"subject_title": "Ship Webhooks"},
	}
	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	fakeHTTP.AssertSent(func(req *httpclienttest.Request) bool {
		if req.URL != "https://hooks.example.com/largo" {
			return false
		}
		if !req.HasHeader("X-Largo-Event", "task.created") {
			return false
		}
		mac := hmac.New(sha256.New, []byte(webhook.Secret))
		mac.Write(req.Body)
		expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		return req.HasHeader("X-Largo-Signature-256", expected)
	})

	client.AssertDatabaseHas("webhook_deliveries", map[string]any{
		"webhook_id":  webhook.ID,
		"event":       "task.created",
		"status_code": 200,
		"success":     true,
	})

	// Owner can pause and delete the webhook.
	client.ActingAs(&owner).
		From("/webhooks").
		PatchJSON(fmt.Sprintf("/projects/%d/webhooks/%d", project.ID, webhook.ID), map[string]any{
			"name":   "CI Hook Updated",
			"url":    "https://hooks.example.com/largo",
			"events": []string{"*"},
			"active": false,
		}).
		AssertRedirect("/webhooks")

	client.AssertDatabaseHas("webhooks", map[string]any{
		"id":     webhook.ID,
		"name":   "CI Hook Updated",
		"events": "*",
		"active": false,
	})

	client.ActingAs(&owner).
		From("/webhooks").
		Delete(fmt.Sprintf("/projects/%d/webhooks/%d", project.ID, webhook.ID)).
		AssertRedirect("/webhooks")

	client.AssertDatabaseMissing("webhooks", map[string]any{"id": webhook.ID})
}
