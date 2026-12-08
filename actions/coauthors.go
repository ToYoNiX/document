// Package actions holds the writes that both the web app and MCP agents
// perform, so each runs the same code either way.
package actions

import (
	"context"
	"errors"

	"go.laravel.com/model"

	"app/models"
)

// ErrCannotCoAuthor rejects deactivated people and the original author.
var ErrCannotCoAuthor = errors.New("co-authors must be active and not the original author")

// AddCoAuthor lets user edit document. Adding an existing co-author is a no-op.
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
