package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// User is an account. Deactivated users can't log in but stay credited on
// what they wrote.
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

	// Token is the access token an agent authenticated with, nil for people
	// using the app in a browser.
	Token *AccessToken `json:"-" db:"-"`
}

// CurrentUser returns the logged-in user, or nil for a guest.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// ManageUsers lets admins list users and create accounts.
func ManageUsers() auth.Ability[User] {
	return admin
}

func admin(_ context.Context, user *User) error {
	return auth.Allow(user.IsAdmin)
}

// DeactivateUser stops admins from deactivating themselves, so another admin
// always has to do it and the last admin can't lock everyone out.
func DeactivateUser(target *User) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == target.ID {
			return auth.Deny("You can't deactivate your own account.")
		}

		return admin(ctx, user)
	}
}
