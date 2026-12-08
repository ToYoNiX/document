// Package coauthors lets a document's original author add and remove co-authors.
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

// NewCoAuthor is the form for adding a co-author.
type NewCoAuthor struct {
	UserID int64 `json:"user_id"`
}

// Rules requires a user.
func (f *NewCoAuthor) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserID, rule.Required))
}

// Store adds an active user other than the author as a co-author. Adding
// someone who already is one changes nothing.
func Store(r *web.Request) *web.Response {
	document, err := manageable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewCoAuthor]()
	if err != nil {
		return web.Fail(err)
	}

	const invalid = "Choose an active user other than the original author."

	user, err := model.Find[models.User](r, form.UserID)
	if db.IsNotFound(err) {
		return web.Invalid("user_id", invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	err = actions.AddCoAuthor(r, &document, &user)
	if errors.Is(err, actions.ErrCannotCoAuthor) {
		return web.Invalid("user_id", invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

// Destroy removes a co-author.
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
