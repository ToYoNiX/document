// Package comments handles posting and editing comments, and admins deleting them.
package comments

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store posts a comment, or a reply to a comment on the same document.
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
		return web.Invalid("parent_id", "You can only reply to a comment on this document.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

// Update replaces a comment's body and marks it edited.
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

// Destroy deletes a comment, keeping its replies in place.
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
