package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// ErrParentElsewhere rejects a reply to a comment on another document.
var ErrParentElsewhere = errors.New("replies must be to a comment on the same document")

// CommentDraft is a new comment or an edit to one. A ParentID makes it a reply.
type CommentDraft struct {
	Body     string `json:"body"`
	ParentID *int64 `json:"parent_id"`
}

// Rules requires a body of at most 10,000 characters.
func (f *CommentDraft) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(10000)))
}

// PostComment adds author's comment, or reply, to document.
func PostComment(ctx context.Context, document *models.Document, author int64, f CommentDraft) (models.Comment, error) {
	if f.ParentID != nil {
		onThisDocument, err := model.Query[models.Comment]().
			WhereEq("id", *f.ParentID).
			WhereEq("document_id", document.ID).
			Exists(ctx)
		if err != nil {
			return models.Comment{}, err
		}
		if !onThisDocument {
			return models.Comment{}, ErrParentElsewhere
		}
	}

	comment := models.Comment{
		DocumentID: document.ID,
		UserID:     author,
		ParentID:   f.ParentID,
		Body:       f.Body,
	}

	return comment, model.Create(ctx, &comment)
}

// EditComment replaces a comment's body and marks it edited.
func EditComment(ctx context.Context, comment *models.Comment, body string) error {
	return model.Update(ctx, comment, db.Values{"body": body, "edited_at": date.Now(ctx)})
}

// DeleteComment marks the comment deleted rather than removing it, so the
// replies under it keep their place in the thread.
func DeleteComment(ctx context.Context, comment *models.Comment) error {
	if comment.DeletedAt != nil {
		return nil
	}

	return model.Update(ctx, comment, db.Values{"deleted_at": date.Now(ctx)})
}
