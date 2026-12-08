// Package deactivations lets admins deactivate and reactivate accounts.
package deactivations

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Store deactivates a user.
func Store(r *web.Request) *web.Response {
	return setDeactivatedAt(r, new(date.Now(r)))
}

// Destroy reactivates a user.
func Destroy(r *web.Request) *web.Response {
	return setDeactivatedAt(r, nil)
}

func setDeactivatedAt(r *web.Request, at *time.Time) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeactivateUser(&user)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &user, db.Values{"deactivated_at": at}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("users.index")
}
