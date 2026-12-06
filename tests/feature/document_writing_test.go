package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnyoneCanWriteADocumentWithNewAndExistingTags(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	backend := client.Create(factories.Tag)

	client.ActingAs(&user).Get("/documents/create").AssertOK().AssertProp("tags.0.name", backend.Name)
	res := client.ActingAs(&user).Post("/documents", url.Values{
		"title":  {"Why the dashboard uses websockets"},
		"body":   {"# Context\nPolling cost us 40% of API CPU."},
		"tags[]": {backend.Name, " DevOps ", "devops"},
	})

	doc, err := model.Query[models.Document]().With("tags").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(documentURL(doc))
	if doc.UserID != user.ID || doc.Title != "Why the dashboard uses websockets" {
		t.Fatalf("unexpected document %+v", doc)
	}
	if len(doc.Tags) != 2 {
		t.Fatalf("got tags %+v, want the existing tag plus one new devops tag", doc.Tags)
	}
	client.AssertDatabaseHas("tags", db.Values{"name": "devops"})
}

func TestADocumentNeedsATitleAndBody(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/documents/create").Post("/documents", url.Values{"title": {""}, "body": {""}}).
		AssertRedirectBackWithErrors("title", "body")
	client.AssertDatabaseCount("documents", 0)
}

func TestTheAuthorCanEditADocumentAndReplaceItsTags(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	old := client.Create(factories.Tag)
	doc := client.Create(factories.Document.For("user", author).Attach("tags", old))

	client.ActingAs(&author).Get(documentURL(doc)+"/edit").AssertOK().AssertProp("document.tags.0.id", old.ID)
	client.ActingAs(&author).Put(documentURL(doc), url.Values{
		"title": {"Revised"}, "body": {"New body"}, "tags[]": {"frontend"},
	}).AssertRedirect(documentURL(doc))

	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, "title": "Revised", "body": "New body"})
	client.AssertDatabaseMissing("document_tag", db.Values{"document_id": doc.ID, "tag_id": old.ID})
	client.AssertDatabaseCount("document_tag", 1)
}

func TestAnAdminCanEditSomeoneElsesDocument(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	doc := client.Create(factories.Document)

	client.ActingAs(&admin).Put(documentURL(doc), url.Values{"title": {"Fixed typo"}, "body": {"b"}}).
		AssertRedirect(documentURL(doc))
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, "title": "Fixed typo", "user_id": doc.UserID})
}

func TestOtherUsersCannotEditADocument(t *testing.T) {
	client := tests.New(t)
	reader := client.Create(factories.User)
	doc := client.Create(factories.Document)

	client.ActingAs(&reader).Get(documentURL(doc) + "/edit").AssertForbidden()
	client.ActingAs(&reader).Put(documentURL(doc), url.Values{"title": {"Hijacked"}, "body": {"b"}}).AssertForbidden()
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, "title": doc.Title})
}
