package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageIsTheDocumentList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertRedirect("/documents")
	client.Get("/documents").AssertRedirect("/login")
}

func TestDocumentsAreListedNewestFirstWithAuthorsAndTags(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	devops := client.Create(factories.Tag)
	older := client.Create(factories.Document)
	newer := client.Create(factories.Document.Attach("tags", devops))

	client.ActingAs(&user).Get("/documents").
		AssertOK().
		AssertInertia("Documents/Index").
		AssertProp("documents.total", 2).
		AssertProp("documents.data.0.id", newer.ID).
		AssertProp("documents.data.0.tags.0.name", devops.Name).
		AssertProp("documents.data.1.id", older.ID).
		AssertProp("documents.data.1.user.id", older.UserID).
		AssertProp("tags.0.name", devops.Name)
}

func TestDocumentsCanBeFilteredByTag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	devops := client.Create(factories.Tag)
	tagged := client.Create(factories.Document.Attach("tags", devops))
	client.Create(factories.Document)

	client.ActingAs(&user).Get("/documents?tag="+devops.Name).
		AssertProp("documents.total", 1).
		AssertProp("documents.data.0.id", tagged.ID).
		AssertProp("filter.tag", devops.Name)
}

func TestADocumentShowsItsWholeThreadOldestFirst(t *testing.T) {
	client := tests.New(t)
	reader := client.Create(factories.User)
	doc := client.Create(factories.Document)
	question := client.Create(factories.Comment.For("document", doc))
	reply := client.Create(factories.Comment.For("document", doc).For("parent", question))
	client.Create(factories.Comment)

	client.ActingAs(&reader).Get(documentURL(doc)).
		AssertOK().
		AssertInertia("Documents/Show").
		AssertProp("document.user.id", doc.UserID).
		AssertProp("document.latest_revision.user.id", doc.UserID).
		AssertProp("comments.0.id", question.ID).
		AssertProp("comments.0.user.id", question.UserID).
		AssertProp("comments.1.id", reply.ID).
		AssertProp("comments.1.parent_id", question.ID).
		AssertPropMissing("comments.2")
}

func TestOnlyTheAuthorMayEditADocumentNotAnAdmin(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))
	reader := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&author).Get(documentURL(doc)).AssertProp("canEdit", true)
	client.ActingAs(&admin).Get(documentURL(doc)).AssertProp("canEdit", false).AssertProp("canManageCoAuthors", false).AssertProp("canDelete", true)
	client.ActingAs(&reader).Get(documentURL(doc)).AssertProp("canEdit", false).AssertProp("canManageCoAuthors", false).AssertProp("canDelete", false)
}

func TestAMissingDocumentIsNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/documents/999999").AssertNotFound()
}

func documentURL(doc models.Document) string {
	return fmt.Sprintf("/documents/%d", doc.ID)
}
