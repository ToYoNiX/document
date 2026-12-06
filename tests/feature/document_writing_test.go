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

	client.ActingAs(&user).From("/documents/create").Post("/documents", url.Values{"title": {""}, "body": {""}}).
		AssertRedirectBackWithErrors("title", "body")
	client.ActingAs(&user).Post("/documents", url.Values{
		"title":  {"Why the dashboard uses websockets"},
		"body":   {"# Context\nPolling cost us 40% of API CPU."},
		"tags[]": {backend.Name, " DevOps ", "devops"},
	}).AssertRedirectContains("/documents/")

	doc, err := model.Query[models.Document]().With("tags").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if doc.UserID != user.ID || len(doc.Tags) != 2 {
		t.Fatalf("got tags %+v, want the existing tag plus a new devops tag", doc.Tags)
	}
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

func TestOnlyTheAuthorOrAnAdminCanUpdateADocument(t *testing.T) {
	client := tests.New(t)
	reader := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	doc := client.Create(factories.Document)
	edit := url.Values{"title": {"Fixed typo"}, "body": {"b"}}

	client.ActingAs(&reader).Get(documentURL(doc) + "/edit").AssertForbidden()
	client.ActingAs(&reader).Put(documentURL(doc), edit).AssertForbidden()
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, "title": doc.Title})

	client.ActingAs(&admin).Put(documentURL(doc), edit).AssertRedirect(documentURL(doc))
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, "title": "Fixed typo", "user_id": doc.UserID})
}
