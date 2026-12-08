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

var ErrParentElsewhere = errors.New("You can only reply to a comment on this document.")

type CommentDraft struct {
	Body     string `json:"body"`
	ParentID *int64 `json:"parent_id"`
}

func (f *CommentDraft) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(10000)))
}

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
