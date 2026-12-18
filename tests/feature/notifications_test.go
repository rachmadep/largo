package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestCheckingRemindersQueuesBackgroundJob(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	queued := queuetest.New(client)

	client.ActingAs(&user).
		From("/dashboard").
		Post("/reminders/check", nil).
		AssertRedirect("/dashboard")

	queued.AssertPushed(func(job queuetest.Job[jobs.SendTaskDueReminders]) bool {
		return job.Job.UserID == user.ID
	})
}

func TestSendTaskDueRemindersJobCreatesNotificationsSendsEmailAndDeduplicates(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	emails := mailtest.New(client)
	broadcasts := broadcasttest.New(client)

	now := client.Now()
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
	nextWeek := now.AddDate(0, 0, 7).Format("2006-01-02")

	overdueTask := client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Fix expired SSL cert"
		task.Status = models.TaskStatusInProgress
		task.Priority = models.TaskPriorityHigh
		task.DueDate = &yesterday
	})
	dueSoonTask := client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Review sprint PRs"
		task.Status = models.TaskStatusTodo
		task.Priority = models.TaskPriorityMedium
		task.DueDate = &tomorrow
	})
	client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Already finished overdue task"
		task.Status = models.TaskStatusDone
		task.DueDate = &yesterday
	})
	client.Create(factories.Task.For(user, "user"), func(task *models.Task) {
		task.Title = "Future task next week"
		task.Status = models.TaskStatusTodo
		task.DueDate = &nextWeek
	})

	client.Attempt(jobs.SendTaskDueReminders{UserID: user.ID}).AssertSucceeded()

	items, err := model.Query[models.Notification]().
		WhereEq("user_id", user.ID).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(items))
	}
	if items[0].Kind != models.NotificationKindOverdue || items[0].TaskID == nil || *items[0].TaskID != overdueTask.ID {
		t.Fatalf("expected first notification to be overdue for task %d, got %+v", overdueTask.ID, items[0])
	}
	if items[1].Kind != models.NotificationKindDueSoon || items[1].TaskID == nil || *items[1].TaskID != dueSoonTask.ID {
		t.Fatalf("expected second notification to be due soon for task %d, got %+v", dueSoonTask.ID, items[1])
	}

	emails.AssertSent(func(m mails.TaskDueReminder, email *mail.Email) bool {
		return email.HasTo(user.Email) && len(m.OverdueTasks) == 1 && len(m.DueSoonTasks) == 1
	})

	broadcasts.AssertBroadcasted(func(e events.WorkspaceUpdated, b broadcasttest.Broadcast) bool {
		return e.UserID == user.ID && e.Entity == "notification" && e.Action == "created" && len(b.Channels) == 1
	})

	// Running the job again inside the 20-hour deduplication window should not create duplicates or send email.
	client.Attempt(jobs.SendTaskDueReminders{UserID: user.ID}).AssertSucceeded()

	countAfter, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if countAfter != 2 {
		t.Fatalf("expected deduplication to keep 2 notifications, got %d", countAfter)
	}
	emails.AssertSentTimes[mails.TaskDueReminder](1)
}

func TestUsersCanMarkReadAndDeleteOwnNotificationsOnly(t *testing.T) {
	client := tests.New(t)
	alice := client.Create(factories.User)
	bob := client.Create(factories.User)

	n1 := models.Notification{
		UserID: alice.ID,
		Kind:   models.NotificationKindOverdue,
		Title:  "Overdue task: Audit logs",
		Body:   "Was due yesterday.",
	}
	if err := model.Create(client.Context(), &n1); err != nil {
		t.Fatal(err)
	}

	n2 := models.Notification{
		UserID: alice.ID,
		Kind:   models.NotificationKindDueSoon,
		Title:  "Task due soon: Ship release",
		Body:   "Due tomorrow.",
	}
	if err := model.Create(client.Context(), &n2); err != nil {
		t.Fatal(err)
	}

	bobNotif := models.Notification{
		UserID: bob.ID,
		Kind:   models.NotificationKindDueSoon,
		Title:  "Bob's reminder",
		Body:   "Private reminder.",
	}
	if err := model.Create(client.Context(), &bobNotif); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&alice).
		From("/dashboard").
		Patch(fmt.Sprintf("/notifications/%d", n1.ID), nil).
		AssertRedirect("/dashboard")

	reloaded1, err := model.Find[models.Notification](client.Context(), n1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded1.ReadAt == nil {
		t.Fatal("expected first notification read_at to be set")
	}

	// Bob cannot modify or delete Alice's notification.
	client.ActingAs(&bob).
		Patch(fmt.Sprintf("/notifications/%d", n2.ID), nil).
		AssertForbidden()
	client.ActingAs(&bob).
		Delete(fmt.Sprintf("/notifications/%d", n2.ID)).
		AssertForbidden()

	// Alice marks all remaining notifications read.
	client.ActingAs(&alice).
		From("/dashboard").
		Post("/notifications/read-all", nil).
		AssertRedirect("/dashboard")

	unreadCount, err := model.Query[models.Notification]().
		WhereEq("user_id", alice.ID).
		WhereNull("read_at").
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if unreadCount != 0 {
		t.Fatalf("expected 0 unread notifications for Alice, got %d", unreadCount)
	}

	// Alice deletes her notification.
	client.ActingAs(&alice).
		From("/dashboard").
		Delete(fmt.Sprintf("/notifications/%d", n1.ID)).
		AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("notifications", map[string]any{"id": n1.ID})
}
