// Package models defines the database models and who may do what with them.
package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Comment is a comment on a document. A reply points at its parent.
type Comment struct {
	ID         int64      `json:"id"`
	DocumentID int64      `json:"document_id"`
	UserID     int64      `json:"user_id"`
	ParentID   *int64     `json:"parent_id"`
	Body       string     `json:"body"`
	EditedAt   *time.Time `json:"edited_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Document *Document `json:"document,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Parent   *Comment  `json:"parent,omitzero" model:"belongs_to"`
	Replies  []Comment `json:"replies,omitzero" model:"has_many,foreign_key=parent_id"`
}

// Thread returns a document's comments flat, oldest first, for the reader to
// nest by parent_id. Deleted comments keep their place but lose their words
// and author.
func Thread(ctx context.Context, document *Document) ([]Comment, error) {
	comments, err := model.Query[Comment]().
		WhereEq("document_id", document.ID).
		With("user").
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	for i, comment := range comments {
		if comment.DeletedAt != nil {
			comments[i].Body, comments[i].UserID, comments[i].User = "", 0, nil
		}
	}

	return comments, nil
}

// UpdateComment lets people edit only their own comments, never a deleted one.
// Admins can't edit anyone's words.
func UpdateComment(comment *Comment) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == comment.UserID && comment.DeletedAt == nil)
	}
}

// DeleteComment lets admins delete any comment.
func DeleteComment() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}
