package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type TaskReminderItem struct {
	ID       int64
	Title    string
	DueDate  string
	Priority string
}

type TaskDueReminder struct {
	UserName     string
	OverdueTasks []TaskReminderItem
	DueSoonTasks []TaskReminderItem
	DashboardURL string
}

func (m TaskDueReminder) Build() mail.Message {
	subject := fmt.Sprintf(
		"Largo Reminder: %d overdue, %d due soon",
		len(m.OverdueTasks),
		len(m.DueSoonTasks),
	)
	if len(m.OverdueTasks) == 0 {
		subject = fmt.Sprintf("Largo Reminder: %d task(s) due soon", len(m.DueSoonTasks))
	} else if len(m.DueSoonTasks) == 0 {
		subject = fmt.Sprintf("Largo Reminder: %d overdue task(s)", len(m.OverdueTasks))
	}

	return mail.Message{
		Subject: subject,
		View:    "mails.task-due-reminder",
		Data:    m,
	}
}
