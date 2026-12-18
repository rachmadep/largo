package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	ProjectRoleMember = "member"
	ProjectRoleAdmin  = "admin"
)

var ProjectRoles = []string{ProjectRoleMember, ProjectRoleAdmin}

type ProjectMember struct {
	model.Model

	ID        int64     `json:"id"`
	ProjectID int64     `json:"project_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
	User    *User    `json:"user,omitzero" model:"belongs_to"`
}
