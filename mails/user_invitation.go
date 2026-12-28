package mails

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/mail"

	"app/models"
)

type UserInvitation struct {
	InviterName string
	Roles       []models.Role
	Token       string
}

func (m UserInvitation) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: "You've been invited to join " + config.From(ctx).App.Name,
		View:    "mails.user-invitation",
		Data:    m,
	}
}
