// Package deactivations lets admins deactivate and reactivate accounts.
package deactivations

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store deactivates a user.
func Store(r *web.Request) *web.Response {
	return setDeactivated(r, true)
}

// Destroy reactivates a user.
func Destroy(r *web.Request) *web.Response {
	return setDeactivated(r, false)
}

func setDeactivated(r *web.Request, deactivated bool) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeactivateUser(&user)); err != nil {
		return web.Fail(err)
	}

	if err := actions.SetDeactivated(r, &user, deactivated); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("users.index")
}
