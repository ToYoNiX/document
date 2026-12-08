package coauthors

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewCoAuthor struct {
	UserID int64 `json:"user_id"`
}

func (f *NewCoAuthor) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required))
}

func Store(r *web.Request) *web.Response {
	document, err := manageable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewCoAuthor]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Find[models.User](r, form.UserID)
	if db.IsNotFound(err) {
		return web.Invalid("user_id", actions.ErrCannotCoAuthor.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	err = actions.AddCoAuthor(r, &document, &user)
	if errors.Is(err, actions.ErrCannotCoAuthor) {
		return web.Invalid("user_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

func Destroy(r *web.Request) *web.Response {
	document, err := manageable(r)
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Detach(r, &document, "co_authors", user.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

func manageable(r *web.Request) (models.Document, error) {
	document, err := models.DocumentFromRoute(r)
	if err != nil {
		return document, err
	}

	return document, auth.Authorize(r, models.ManageCoAuthors(&document))
}
