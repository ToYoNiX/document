// Package models defines the database models and who may do what with them.
package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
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
