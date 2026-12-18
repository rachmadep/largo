package models

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

var APITokenAbilities = []string{"read", "write", "exports"}

type APIToken struct {
	model.Model

	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Name        string     `json:"name"`
	TokenHash   string     `json:"-"`
	TokenPrefix string     `json:"token_prefix"`
	Abilities   string     `json:"abilities"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (t APIToken) AbilityList() []string {
	var parsed []string
	if err := json.Unmarshal([]byte(t.Abilities), &parsed); err != nil {
		return nil
	}
	return parsed
}

func (t APIToken) HasAbility(ability string) bool {
	return slices.Contains(t.AbilityList(), ability)
}

func (t APIToken) IsExpired(now time.Time) bool {
	return t.ExpiresAt != nil && !now.Before(*t.ExpiresAt)
}

func DeleteAPIToken(token *APIToken) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == token.UserID)
	}
}
