package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Document struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	User           *User              `json:"user,omitzero" model:"belongs_to"`
	CoAuthors      []User             `json:"co_authors,omitzero" model:"belongs_to_many,table=document_user,related_column=user_id"`
	Tags           []Tag              `json:"tags,omitzero" model:"belongs_to_many"`
	Comments       []Comment          `json:"comments,omitzero" model:"has_many"`
	Revisions      []DocumentRevision `json:"revisions,omitzero" model:"has_many"`
	LatestRevision *DocumentRevision  `json:"latest_revision,omitzero" model:"has_one,of_many=latest"`
}

func UpdateDocument(document *Document) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin || user.ID == document.UserID)
	}
}
