package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users keeps deactivated accounts out: they can't log in, and anyone already
// logged in is logged out on their next request.
type Users struct {
	auth.ModelUsers[User]
}

// Active leaves out deactivated users.
func Active(q *model.Builder[User]) *model.Builder[User] {
	return q.WhereNull("deactivated_at")
}

// Find returns an active user by ID.
func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().Scope(Active).Find(ctx, id)

	return auth.Found(&user, err)
}

// FindForLogin returns an active user by email.
func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().Scope(Active).Where("email", "=", email).First(ctx)

	return auth.Found(&user, err)
}
