package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestAnAdminDeletingADocumentHidesItEverywhere(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	author := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))
	kept := client.Create(factories.Document)

	client.ActingAs(&admin).Delete(documentURL(doc)).AssertRedirect("/documents")

	client.AssertDatabaseHas("document_revisions", db.Values{fieldDocumentID: doc.ID})
	client.ActingAs(&author).Get("/documents").AssertProp("documents.total", 1).AssertProp("documents.data.0.id", kept.ID)
	for _, path := range []string{"", "/edit", "/revisions"} {
		client.ActingAs(&author).Get(documentURL(doc) + path).AssertNotFound()
	}
	client.ActingAs(&author).Post(commentsURL(doc), url.Values{fieldBody: {"hello?"}}).AssertNotFound()
}

func TestOnlyAdminsCanDeleteDocuments(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))

	client.ActingAs(&author).Delete(documentURL(doc)).AssertForbidden()
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, fieldDeletedAt: nil})
}

func TestADeletedCommentKeepsItsRepliesButHidesItsContent(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	author := client.Create(factories.User)
	doc := client.Create(factories.Document)
	rude := client.Create(factories.Comment.For("document", doc).For("user", author))
	reply := client.Create(factories.Comment.For("document", doc).For("parent", rude))

	client.ActingAs(&admin).Delete(commentURL(rude)).AssertRedirect(documentURL(doc))

	client.AssertDatabaseHas("comments", db.Values{"id": reply.ID, fieldParentID: rude.ID})
	client.ActingAs(&admin).Get(documentURL(doc)).
		AssertProp("comments.0.id", rude.ID).
		AssertProp("comments.0.body", "").
		AssertProp("comments.0.user_id", 0).
		AssertPropMissing("comments.0.user").
		AssertProp("comments.1.body", reply.Body)
	client.ActingAs(&author).Put(commentURL(rude), url.Values{fieldBody: {"un-delete"}}).AssertForbidden()
}

func TestOnlyAdminsCanDeleteComments(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	comment := client.Create(factories.Comment.For("user", author))

	client.ActingAs(&author).Delete(commentURL(comment)).AssertForbidden()
	client.AssertDatabaseHas("comments", db.Values{"id": comment.ID, fieldDeletedAt: nil})
}
