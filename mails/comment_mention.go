package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type CommentMention struct {
	MentionerName string
	TaskTitle     string
	CommentBody   string
	TaskURL       string
}

func (m CommentMention) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s mentioned you in \"%s\"", m.MentionerName, m.TaskTitle),
		View:    "mails.comment-mention",
		Data:    m,
	}
}
