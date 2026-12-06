// Package factories builds models for tests.
package factories

import (
	"context"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

// Tag makes a tag with a unique one-word name.
var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{Name: fake.Unique().Word()}
})

// Document makes a document whose first revision is by its author.
var Document = factory.New(func(*factory.Faker) models.Document {
	return models.Document{}
}).For("user", User).AfterCreating(func(ctx context.Context, doc *models.Document) error {
	fake := factory.FakerOf(ctx)

	return model.Create(ctx, &models.DocumentRevision{
		DocumentID: doc.ID, UserID: doc.UserID, Title: fake.Sentence(), Body: fake.Paragraph(),
	})
})

// Comment makes a top-level comment by a new user on a new document.
var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Paragraph()}
}).For("document", Document).For("user", User)

// Revision needs .For("document", doc); documents already get a first revision.
var Revision = factory.New(func(fake *factory.Faker) models.DocumentRevision {
	return models.DocumentRevision{
		Title: fake.Sentence(),
		Body:  fake.Paragraph(),
	}
}).For("user", User)
