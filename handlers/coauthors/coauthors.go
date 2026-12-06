package coauthors

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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

	user, err := model.Query[models.User]().WhereNull("deactivated_at").Find(r, form.UserID)
	if err != nil || user.ID == document.UserID {
		return web.Invalid("user_id", "Choose an active user other than the original author.")
	}

	already, err := models.IsCoAuthor(r, &document, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !already {
		if err := model.Attach(r, &document, "co_authors", user.ID); err != nil {
			return web.Fail(err)
		}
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
	document, err := model.FromRoute[models.Document](r, "document")
	if err != nil {
		return document, err
	}

	return document, auth.Authorize(r, models.ManageCoAuthors(&document))
}
