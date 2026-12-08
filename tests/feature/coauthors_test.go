package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheAuthorCanAddACoAuthorWhoCanThenEdit(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	helper := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))
	coAuthors := documentURL(doc) + "/co-authors"

	client.ActingAs(&helper).Put(documentURL(doc), edit("Too early", latestRevision(client.Context(), t, doc).ID)).AssertForbidden()
	client.ActingAs(&author).Post(coAuthors, coAuthor(helper.ID)).AssertRedirect(documentURL(doc))
	client.ActingAs(&author).Post(coAuthors, coAuthor(helper.ID)).AssertRedirect(documentURL(doc))

	client.AssertDatabaseCount("document_user", 1)
	client.ActingAs(&helper).Get(documentURL(doc)).AssertProp("document.co_authors.0.id", helper.ID)
	client.ActingAs(&helper).Put(documentURL(doc), edit("Improved", latestRevision(client.Context(), t, doc).ID)).
		AssertRedirect(documentURL(doc))
	client.AssertDatabaseHas("document_revisions", db.Values{fieldDocumentID: doc.ID, fieldUserID: helper.ID, fieldTitle: "Improved"})
}

func TestAnAdminIsAnOrdinaryAuthorOnTheirOwnDocuments(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	helper := client.Create(factories.User)
	own := client.Create(factories.Document.For("user", admin))
	shared := client.Create(factories.Document.Attach("co_authors", admin))

	client.ActingAs(&admin).Post(documentURL(own)+"/co-authors", coAuthor(helper.ID)).
		AssertRedirect(documentURL(own))
	client.ActingAs(&admin).Put(documentURL(own), edit("Mine", latestRevision(client.Context(), t, own).ID)).
		AssertRedirect(documentURL(own))
	client.ActingAs(&admin).Put(documentURL(shared), edit("Helped", latestRevision(client.Context(), t, shared).ID)).
		AssertRedirect(documentURL(shared))
	client.AssertDatabaseHas("document_user", db.Values{fieldDocumentID: own.ID, fieldUserID: helper.ID})
}

func TestNeitherAdminsNorCoAuthorsCanManageCoAuthors(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	helper := client.Create(factories.User)
	doc := client.Create(factories.Document.Attach("co_authors", helper))

	client.ActingAs(&admin).Get(documentURL(doc) + "/edit").AssertForbidden()
	client.ActingAs(&admin).Put(documentURL(doc), edit("Rewrite", latestRevision(client.Context(), t, doc).ID)).
		AssertForbidden()
	client.ActingAs(&admin).Post(documentURL(doc)+"/co-authors", coAuthor(admin.ID)).
		AssertForbidden()
	client.ActingAs(&admin).Delete(fmt.Sprintf("%s/co-authors/%d", documentURL(doc), helper.ID)).AssertForbidden()
	client.ActingAs(&helper).Post(documentURL(doc)+"/co-authors", coAuthor(admin.ID)).
		AssertForbidden()

	client.AssertDatabaseCount("document_user", 1)
	client.AssertDatabaseHas("document_user", db.Values{fieldDocumentID: doc.ID, fieldUserID: helper.ID})
}

func TestOnlyActiveUsersOtherThanTheAuthorCanBeAdded(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	former := client.Create(factories.User)
	deactivate(client.Context(), t, &former)
	doc := client.Create(factories.Document.For("user", author))

	for _, id := range []int64{author.ID, former.ID, 999999} {
		client.ActingAs(&author).From(documentURL(doc)).Post(documentURL(doc)+"/co-authors", coAuthor(id)).
			AssertRedirectBackWithErrors(fieldUserID)
	}
	client.AssertDatabaseCount("document_user", 0)
}

func TestOnlyTheAuthorGetsActiveUsersToPickCoAuthorsFrom(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	helper := client.Create(factories.User)
	former := client.Create(factories.User)
	deactivate(client.Context(), t, &former)
	doc := client.Create(factories.Document.For("user", author))
	client.ActingAs(&author).Post(documentURL(doc)+"/co-authors", coAuthor(client.Create(factories.User).ID))

	client.ActingAs(&author).Get(documentURL(doc)).
		AssertProp("coAuthorCandidates.0.id", helper.ID).
		AssertPropMissing("coAuthorCandidates.1")
	client.ActingAs(&helper).Get(documentURL(doc)).AssertPropMissing("coAuthorCandidates")
}

func coAuthor(id int64) url.Values {
	return url.Values{fieldUserID: {strconv.FormatInt(id, 10)}}
}
