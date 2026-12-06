package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	IsAdmin         bool       `json:"is_admin" db:",default"`
	DeactivatedAt   *time.Time `json:"deactivated_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Documents []Document `json:"documents,omitzero" model:"has_many"`
	Comments  []Comment  `json:"comments,omitzero" model:"has_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}
