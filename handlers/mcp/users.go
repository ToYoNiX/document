package mcp

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var listUsers = newTool(models.UsersManage, "list_users",
	"List every account, including deactivated ones.",
	func(ctx context.Context, _ struct{}) (any, error) {
		if err := auth.Authorize(ctx, models.ManageUsers()); err != nil {
			return nil, err
		}

		users, err := model.Query[models.User]().OrderBy("name").Get(ctx)

		return map[string]any{"users": users}, err
	})

type newUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password" jsonschema:"a temporary password of at least 8 characters"`
	IsAdmin  bool   `json:"is_admin,omitempty"`
}

var createUser = newTool(models.UsersManage, "create_user",
	"Create an account. There is no sign-up, so this is how people join.",
	func(ctx context.Context, in newUser) (any, error) {
		if err := auth.Authorize(ctx, models.ManageUsers()); err != nil {
			return nil, err
		}

		form := actions.NewUser{Name: in.Name, Email: strings.ToLower(in.Email), Password: in.Password, IsAdmin: in.IsAdmin}
		if err := validate(ctx, &form); err != nil {
			return nil, err
		}

		return actions.CreateUser(ctx, form)
	})

type userRef struct {
	UserID int64 `json:"user_id"`
}

var deactivateUser = newTool(models.UsersManage, "deactivate_user",
	"Stop someone from logging in. Everything they wrote stays.",
	func(ctx context.Context, in userRef) (any, error) {
		return setDeactivated(ctx, in, true)
	})

var reactivateUser = newTool(models.UsersManage, "reactivate_user",
	"Let a deactivated person log in again.",
	func(ctx context.Context, in userRef) (any, error) {
		return setDeactivated(ctx, in, false)
	})

func setDeactivated(ctx context.Context, in userRef, deactivated bool) (any, error) {
	user, err := model.Find[models.User](ctx, in.UserID)
	if err != nil {
		return nil, err
	}

	if err := auth.Authorize(ctx, models.DeactivateUser(&user)); err != nil {
		return nil, err
	}

	return user, actions.SetDeactivated(ctx, &user, deactivated)
}
