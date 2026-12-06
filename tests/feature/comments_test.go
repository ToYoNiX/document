package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func commentsURL(doc models.Document) string {
	return documentURL(doc) + "/comments"
}

func commentURL(comment models.Comment) string {
	return fmt.Sprintf("/comments/%d", comment.ID)
}

func TestAnyoneCanCommentAndReplyToAnyDepth(t *testing.T) {
	client := tests.New(t)
	asker := client.Create(factories.User)
	answerer := client.Create(factories.User)
	doc := client.Create(factories.Document)
	question := client.Create(factories.Comment.For("document", doc).For("user", asker))
	answer := client.Create(factories.Comment.For("document", doc).For("parent", question))

	client.ActingAs(&asker).Post(commentsURL(doc), url.Values{fieldBody: {"Why not plain HTTP?"}}).
		AssertRedirect(documentURL(doc))
	client.ActingAs(&answerer).Post(commentsURL(doc), url.Values{
		fieldBody: {"Polling killed the API."}, fieldParentID: {strconv.FormatInt(answer.ID, 10)},
	}).AssertRedirect(documentURL(doc))

	client.AssertDatabaseHas("comments", db.Values{
		fieldDocumentID: doc.ID, fieldUserID: asker.ID, fieldParentID: nil, fieldBody: "Why not plain HTTP?",
	})
	client.AssertDatabaseHas("comments", db.Values{
		fieldDocumentID: doc.ID, fieldUserID: answerer.ID, fieldParentID: answer.ID, fieldBody: "Polling killed the API.",
	})
}

func TestARepliesParentMustBeOnTheSameDocument(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	doc := client.Create(factories.Document)
	elsewhere := client.Create(factories.Comment)

	for _, parent := range []string{strconv.FormatInt(elsewhere.ID, 10), "999999"} {
		client.ActingAs(&user).From(documentURL(doc)).Post(commentsURL(doc), url.Values{fieldBody: {"hi"}, fieldParentID: {parent}}).
			AssertRedirectBackWithErrors(fieldParentID)
	}
	client.ActingAs(&user).From(documentURL(doc)).Post(commentsURL(doc), url.Values{fieldBody: {""}}).
		AssertRedirectBackWithErrors(fieldBody)
	client.AssertDatabaseCount("comments", 1)
}

func TestPeopleCanEditTheirOwnCommentsAndItShowsAsEdited(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	comment := client.Create(factories.Comment.For("user", author))

	client.ActingAs(&author).Put(commentURL(comment), url.Values{fieldBody: {"Clarified"}}).
		AssertRedirect(fmt.Sprintf("/documents/%d", comment.DocumentID))

	client.AssertDatabaseHas("comments", db.Values{"id": comment.ID, fieldBody: "Clarified"})
	client.AssertDatabaseMissing("comments", db.Values{"id": comment.ID, "edited_at": nil})
}

func TestNobodyElseCanEditAComment(t *testing.T) {
	client := tests.New(t)
	other := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	comment := client.Create(factories.Comment)

	client.ActingAs(&other).Put(commentURL(comment), url.Values{fieldBody: {"Words in your mouth"}}).AssertForbidden()
	client.ActingAs(&admin).Put(commentURL(comment), url.Values{fieldBody: {"Words in your mouth"}}).AssertForbidden()
	client.AssertDatabaseHas("comments", db.Values{"id": comment.ID, fieldBody: comment.Body, "edited_at": nil})
}
