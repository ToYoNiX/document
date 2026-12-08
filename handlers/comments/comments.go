// Package comments handles posting and editing comments, and admins deleting them.
package comments

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Form is a new comment or an edit to one. A ParentID makes it a reply.
type Form struct {
	Body     string `json:"body"`
	ParentID *int64 `json:"parent_id"`
}

// Rules requires a body of at most 10,000 characters.
func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(10000)))
}

// Store posts a comment, or a reply to a comment on the same document.
func Store(r *web.Request) *web.Response {
	document, err := models.DocumentFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ParentID != nil {
		onThisDocument, err := model.Query[models.Comment]().
			WhereEq("id", *form.ParentID).
			WhereEq("document_id", document.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !onThisDocument {
			return web.Invalid("parent_id", "You can only reply to a comment on this document.")
		}
	}

	comment := models.Comment{
		DocumentID: document.ID,
		UserID:     models.CurrentUser(r).ID,
		ParentID:   form.ParentID,
		Body:       form.Body,
	}
	if err := model.Create(r, &comment); err != nil {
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

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &comment, db.Values{"body": form.Body, "edited_at": time.Now()}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", comment.DocumentID)
}

// Destroy marks the comment deleted rather than removing it, so the replies
// under it keep their place in the thread.
func Destroy(r *web.Request) *web.Response {
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteComment()); err != nil {
		return web.Fail(err)
	}

	if comment.DeletedAt == nil {
		if err := model.Update(r, &comment, db.Values{"deleted_at": time.Now()}); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("documents.show", "document", comment.DocumentID)
}
