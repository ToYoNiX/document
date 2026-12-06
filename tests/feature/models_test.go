package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestADocumentLoadsItsAuthorTagsAndCommentThread(t *testing.T) {
	client := tests.New(t)
	tags := client.CreateMany(2, factories.Tag)
	doc := client.Create(factories.Document.Attach("tags", tags[0], tags[1]))
	question := client.Create(factories.Comment.For("document", doc))
	answer := client.Create(factories.Comment.For("document", doc).For("parent", question))
	client.Create(factories.Comment.For("document", doc).For("parent", answer))

	loaded, err := model.Query[models.Document]().
		With("user", "tags", "comments.replies.replies").
		Find(client.Context(), doc.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.User == nil || loaded.User.ID != doc.UserID {
		t.Fatalf("author not loaded")
	}
	if len(loaded.Tags) != 2 {
		t.Fatalf("got %d tags, want 2", len(loaded.Tags))
	}

	var top []models.Comment
	for _, c := range loaded.Comments {
		if c.ParentID == nil {
			top = append(top, c)
		}
	}
	if len(top) != 1 || top[0].ID != question.ID {
		t.Fatalf("want exactly the question at the top level, got %+v", top)
	}
	replies := top[0].Replies
	if len(replies) != 1 || replies[0].ID != answer.ID || len(replies[0].Replies) != 1 {
		t.Fatalf("reply thread not loaded: %+v", replies)
	}
}

func TestATagListsEveryDocumentCarryingIt(t *testing.T) {
	client := tests.New(t)
	devops := client.Create(factories.Tag)
	client.CreateMany(3, factories.Document.Attach("tags", devops))
	client.Create(factories.Document)

	tag, err := model.Query[models.Tag]().With("documents").Find(client.Context(), devops.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tag.Documents) != 3 {
		t.Fatalf("got %d documents, want 3", len(tag.Documents))
	}
}
