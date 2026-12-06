package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{Name: fake.Unique().Word()}
})

var Document = factory.New(func(fake *factory.Faker) models.Document {
	return models.Document{
		Title: fake.Sentence(),
		Body:  fake.Paragraph(),
	}
}).For("user", User)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Paragraph()}
}).For("document", Document).For("user", User)

var Revision = factory.New(func(fake *factory.Faker) models.DocumentRevision {
	return models.DocumentRevision{
		Title: fake.Sentence(),
		Body:  fake.Paragraph(),
	}
}).For("document", Document).For("user", User)
