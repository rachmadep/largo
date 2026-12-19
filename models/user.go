package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/feature"
	"go.laravel.com/mail"
)

type User struct {
	ID                 int64            `json:"id"`
	Name               string           `json:"name"`
	Email              string           `json:"email"`
	EmailVerifiedAt    *time.Time       `json:"email_verified_at"`
	Password           *string          `json:"-"`
	Provider           *social.Provider `json:"provider"`
	ProviderID         *string          `json:"-"`
	CurrentWorkspaceID *int64           `json:"current_workspace_id"`
	RememberToken      *string          `json:"-"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

var (
	_ auth.Authenticatable = User{}
	_ auth.MustVerifyEmail = User{}
)

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}
	return *u.Password
}

func (u User) HasPassword() bool {
	return u.Password != nil && *u.Password != ""
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
