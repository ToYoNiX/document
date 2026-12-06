package feature_test

import (
	"fmt"
	"net/url"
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

	client.ActingAs(&helper).Put(documentURL(doc), edit("Too early", latestRevision(t, client.Context(), doc).ID)).AssertForbidden()
	client.ActingAs(&author).Post(coAuthors, url.Values{"user_id": {fmt.Sprint(helper.ID)}}).AssertRedirect(documentURL(doc))
	client.ActingAs(&author).Post(coAuthors, url.Values{"user_id": {fmt.Sprint(helper.ID)}}).AssertRedirect(documentURL(doc))

	client.AssertDatabaseCount("document_user", 1)
	client.ActingAs(&helper).Get(documentURL(doc)).AssertProp("canEdit", true).AssertProp("canManageCoAuthors", false).
		AssertProp("document.co_authors.0.id", helper.ID)
	client.ActingAs(&helper).Put(documentURL(doc), edit("Improved", latestRevision(t, client.Context(), doc).ID)).
		AssertRedirect(documentURL(doc))
	client.AssertDatabaseHas("document_revisions", db.Values{"document_id": doc.ID, "user_id": helper.ID, "title": "Improved"})
}

func TestCoAuthorsCannotManageCoAuthors(t *testing.T) {
	client := tests.New(t)
	helper := client.Create(factories.User)
	someone := client.Create(factories.User)
	doc := client.Create(factories.Document.Attach("co_authors", helper))

	client.ActingAs(&helper).Post(documentURL(doc)+"/co-authors", url.Values{"user_id": {fmt.Sprint(someone.ID)}}).
		AssertForbidden()
	client.ActingAs(&helper).Delete(fmt.Sprintf("%s/co-authors/%d", documentURL(doc), helper.ID)).AssertForbidden()
}

func TestAnAdminCanManageCoAuthorsButNotEdit(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	helper := client.Create(factories.User)
	doc := client.Create(factories.Document.Attach("co_authors", helper))

	client.ActingAs(&admin).Get(documentURL(doc) + "/edit").AssertForbidden()
	client.ActingAs(&admin).Put(documentURL(doc), edit("Admin rewrite", latestRevision(t, client.Context(), doc).ID)).
		AssertForbidden()
	client.ActingAs(&admin).Delete(fmt.Sprintf("%s/co-authors/%d", documentURL(doc), helper.ID)).
		AssertRedirect(documentURL(doc))

	client.AssertDatabaseCount("document_user", 0)
	client.ActingAs(&helper).Get(documentURL(doc)).AssertProp("canEdit", false)
}

func TestOnlyActiveUsersOtherThanTheAuthorCanBeAdded(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	former := client.Create(factories.User)
	deactivate(t, client.Context(), &former)
	doc := client.Create(factories.Document.For("user", author))

	for _, id := range []int64{author.ID, former.ID, 999999} {
		client.ActingAs(&author).From(documentURL(doc)).Post(documentURL(doc)+"/co-authors", url.Values{"user_id": {fmt.Sprint(id)}}).
			AssertRedirectBackWithErrors("user_id")
	}
	client.AssertDatabaseCount("document_user", 0)
}
