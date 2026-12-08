package comments

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	document, err := models.DocumentFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.CommentDraft]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.PostComment(r, &document, models.CurrentUser(r).ID, form)
	if errors.Is(err, actions.ErrParentElsewhere) {
		return web.Invalid("parent_id", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

func Update(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateComment(&comment)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.CommentDraft]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.EditComment(r, &comment, form.Body); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", comment.DocumentID)
}

func Destroy(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteComment()); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteComment(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", comment.DocumentID)
}
