package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Document struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Tags     []Tag     `json:"tags,omitzero" model:"belongs_to_many"`
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}

func UpdateDocument(document *Document) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin || user.ID == document.UserID)
	}
}
