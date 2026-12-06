package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type Document struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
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

// UpdateDocument lets the original author and co-authors edit. Admins can't
// edit anyone's work; they can only manage co-authors and delete.
func UpdateDocument(document *Document) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == document.UserID {
			return nil
		}

		coAuthor, err := IsCoAuthor(ctx, document, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(coAuthor)
	}
}

func ManageCoAuthors(document *Document) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin || user.ID == document.UserID)
	}
}

func IsCoAuthor(ctx context.Context, document *Document, userID int64) (bool, error) {
	return db.Table("document_user").
		Where("document_id", "=", document.ID).
		Where("user_id", "=", userID).
		Exists(ctx)
}
