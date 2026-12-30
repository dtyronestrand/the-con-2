package models

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	model.Model
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Tasks []Task `json:"tasks,omitzero" model:"has_many,scope=Active"`
	Notes []Note `json:"notes,omitzero" model:"has_many,scope=Active"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return u.ID.String()
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
