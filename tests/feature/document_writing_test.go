package feature_test

import (
	"context"
	"net/url"
	"strconv"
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

	client.ActingAs(&user).From("/documents/create").Post("/documents", url.Values{fieldTitle: {""}, fieldBody: {""}}).
		AssertRedirectBackWithErrors(fieldTitle, fieldBody)
	client.ActingAs(&user).Post("/documents", url.Values{
		fieldTitle: {"Why the dashboard uses websockets"},
		fieldBody:  {"# Context\nPolling cost us 40% of API CPU."},
		fieldTags:  {backend.Name, " DevOps ", "devops"},
	}).AssertRedirectContains("/documents/")

	doc, err := model.Query[models.Document]().With("tags").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if doc.UserID != user.ID || len(doc.Tags) != 2 {
		t.Fatalf("got tags %+v, want the existing tag plus a new devops tag", doc.Tags)
	}
	client.AssertDatabaseHas("document_revisions", db.Values{
		fieldDocumentID: doc.ID, fieldUserID: user.ID, fieldTitle: "Why the dashboard uses websockets",
	})
}

func TestAnEditAddsARevisionAndKeepsTheOldOne(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	old := client.Create(factories.Tag)
	doc := client.Create(factories.Document.For("user", author).Attach("tags", old))
	first := latestRevision(client.Context(), t, doc)

	client.ActingAs(&author).Get(documentURL(doc)+"/edit").AssertOK().AssertInertia("Documents/Edit").AssertProp("document.latest_revision.id", first.ID)
	client.ActingAs(&author).Put(documentURL(doc), edit("Revised", first.ID, "frontend")).AssertRedirect(documentURL(doc))

	client.AssertDatabaseCount("document_revisions", 2)
	client.AssertDatabaseHas("document_revisions", db.Values{"id": first.ID, fieldTitle: first.Title})
	if latest := latestRevision(client.Context(), t, doc); latest.Title != "Revised" || latest.UserID != author.ID {
		t.Fatalf("latest revision is %+v", latest)
	}
	client.AssertDatabaseMissing("document_tag", db.Values{fieldDocumentID: doc.ID, "tag_id": old.ID})
	client.ActingAs(&author).Get(documentURL(doc)+"/revisions").AssertInertia("Documents/History").AssertProp("revisions.0.title", "Revised").
		AssertProp("revisions.1.id", first.ID)
}

func TestAnEditBasedOnAnOldRevisionIsRejected(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))
	base := latestRevision(client.Context(), t, doc)
	client.ActingAs(&author).Put(documentURL(doc), edit("First save", base.ID))

	client.ActingAs(&author).From(documentURL(doc)+"/edit").Put(documentURL(doc), edit("Second save", base.ID)).
		AssertRedirectBackWithErrors(fieldBaseRevisionID)
	client.AssertDatabaseMissing("document_revisions", db.Values{fieldTitle: "Second save"})
}

func TestChangingOnlyTagsAddsNoRevision(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))
	base := latestRevision(client.Context(), t, doc)

	client.ActingAs(&author).Put(documentURL(doc), url.Values{
		fieldTitle: {base.Title}, fieldBody: {base.Body}, fieldTags: {"ops"}, fieldBaseRevisionID: {strconv.FormatInt(base.ID, 10)},
	}).AssertRedirect(documentURL(doc))

	client.AssertDatabaseCount("document_revisions", 1)
	client.AssertDatabaseCount("document_tag", 1)
}

func TestOtherUsersCannotEditADocument(t *testing.T) {
	client := tests.New(t)
	reader := client.Create(factories.User)
	doc := client.Create(factories.Document)
	base := latestRevision(client.Context(), t, doc)

	client.ActingAs(&reader).Get(documentURL(doc) + "/edit").AssertForbidden()
	client.ActingAs(&reader).Put(documentURL(doc), edit("Hijacked", base.ID)).AssertForbidden()
	client.AssertDatabaseCount("document_revisions", 1)
}

func edit(title string, base int64, tags ...string) url.Values {
	return url.Values{fieldTitle: {title}, fieldBody: {"Revised body."}, fieldTags: tags, fieldBaseRevisionID: {strconv.FormatInt(base, 10)}}
}

func latestRevision(ctx context.Context, t *testing.T, doc models.Document) models.DocumentRevision {
	t.Helper()
	revision, err := model.Query[models.DocumentRevision]().WhereEq(fieldDocumentID, doc.ID).Latest("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return revision
}
