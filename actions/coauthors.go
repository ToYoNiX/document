package actions

import (
	"context"
	"errors"

	"go.laravel.com/model"

	"app/models"
)

var ErrCannotCoAuthor = errors.New("Choose an active user other than the original author.")

func AddCoAuthor(ctx context.Context, document *models.Document, user *models.User) error {
	if user.DeactivatedAt != nil || user.ID == document.UserID {
		return ErrCannotCoAuthor
	}

	already, err := models.IsCoAuthor(ctx, document, user.ID)
	if err != nil || already {
		return err
	}

	return model.Attach(ctx, document, "co_authors", user.ID)
}
