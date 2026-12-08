package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Document is a decision record. Its title and body live in its revisions.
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

// UpdateDocument lets the original author and co-authors edit, admins
// included. Being an admin grants no rights over other people's documents.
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

// ManageCoAuthors is for the original author alone, admin or not, so nobody
// can grant themselves edit access to someone else's document.
func ManageCoAuthors(document *Document) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == document.UserID)
	}
}

// IsCoAuthor reports whether the user is one of the document's co-authors.
func IsCoAuthor(ctx context.Context, document *Document, userID int64) (bool, error) {
	return db.Table("document_user").
		Where("document_id", "=", document.ID).
		Where("user_id", "=", userID).
		Exists(ctx)
}

// Listing is every document that isn't deleted, recently changed first,
// optionally only those tagged tag.
func Listing(tag string) *model.Builder[Document] {
	query := model.Query[Document]().WhereNull("deleted_at").With("user", "tags", "latest_revision").Latest("updated_at").Latest("id")
	if tag != "" {
		query = query.WhereRelationEq("tags", "name", tag)
	}

	return query
}

// DocumentFromRoute reads the {document} route parameter. Deleted documents
// are treated as missing everywhere.
func DocumentFromRoute(r model.Request) (Document, error) {
	return unlessDeleted(model.FromRoute[Document](r, "document"))
}

// FindDocument finds a document by ID, treating deleted ones as missing.
func FindDocument(ctx context.Context, id int64) (Document, error) {
	return unlessDeleted(model.Find[Document](ctx, id))
}

func unlessDeleted(document Document, err error) (Document, error) {
	if err == nil && document.DeletedAt != nil {
		err = &db.NotFoundError{Table: "documents"}
	}

	return document, err
}

// DeleteDocument lets admins delete any document.
func DeleteDocument() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}
