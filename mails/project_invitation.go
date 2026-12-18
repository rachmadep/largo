package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type ProjectInvitation struct {
	ProjectName string
	InviterName string
	Role        string
	AcceptURL   string
	ExpiresAt   string
}

func (m ProjectInvitation) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s invited you to %s on Largo", m.InviterName, m.ProjectName),
		View:    "mails.project-invitation",
		Data:    m,
	}
}
