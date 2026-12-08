package feature_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// mcp sends a JSON-RPC request as an MCP client does, which accepts both
// JSON and event streams.
func mcp(client *laraveltest.Client, token, method string, params any) *webtest.Response {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		panic(err)
	}
	request := httptest.NewRequestWithContext(client.Context(), http.MethodPost, "/api/mcp", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")

	return client.WithToken(token).Do(request)
}

// Tool arguments. Route parameters keep their route names, and a document's
// tags are a JSON list rather than a form's tags[].
const (
	argDocument = "document"
	argTags     = "tags"
)

func callTool(client *laraveltest.Client, token, name string, arguments map[string]any) *webtest.Response {
	return mcp(client, token, "tools/call", map[string]any{fieldName: name, "arguments": arguments})
}

func TestAgentsSeeOnlyTheToolsTheirTokenGrants(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := issueToken(client, user, models.DocumentsRead, models.CommentsCreate)

	mcp(client, token, "tools/list", map[string]any{}).AssertOK().AssertJSONMatches(func(j *webtest.JSON) {
		j.Count("result.tools", 4).
			Equals("result.tools.0.name", "add_comment").
			Equals("result.tools.1.name", "get_document").
			Equals("result.tools.2.name", "list_documents").
			Equals("result.tools.3.name", "list_revisions").
			Etc()
	})

	doc := client.Create(factories.Document.For("user", user))
	callTool(client, token, "delete_document", map[string]any{argDocument: doc.ID}).AssertJSONPath("error.code", -32602)
	client.AssertDatabaseHas("documents", db.Values{"id": doc.ID, fieldDeletedAt: nil})
}

func TestOnlyUsableTokensOfActiveUsersGetIn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	user := client.Create(factories.User)
	expiring := issueToken(client, user, models.DocumentsRead)
	revoked := issueToken(client, user, models.DocumentsRead)
	leaver := client.Create(factories.User)
	leaversToken := issueToken(client, leaver, models.DocumentsRead)

	mcp(client, expiring, "tools/list", map[string]any{}).AssertOK()
	tokens, err := model.Query[models.AccessToken]().WhereEq("user_id", user.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].LastUsedAt == nil {
		t.Fatal("want the token's last use recorded")
	}

	client.ActingAs(&user).Delete(fmt.Sprintf("/access-tokens/%d", tokens[1].ID)).AssertRedirect("/access-tokens")
	client.ActingAs(&admin).Post(fmt.Sprintf("/users/%d/deactivation", leaver.ID), nil).AssertRedirect("/users")

	mcp(client, "", "tools/list", map[string]any{}).AssertUnauthorized()
	mcp(client, "doc_madeup", "tools/list", map[string]any{}).AssertUnauthorized()
	mcp(client, revoked, "tools/list", map[string]any{}).AssertUnauthorized()
	mcp(client, leaversToken, "tools/list", map[string]any{}).AssertUnauthorized()

	client.Travel(8 * 24 * time.Hour)
	mcp(client, expiring, "tools/list", map[string]any{}).AssertUnauthorized()
}

func TestAgentEditsAreCreditedToTheTokensOwner(t *testing.T) {
	const stale = "Stale"
	client := tests.New(t)
	author := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", author))
	token := issueToken(client, author, models.DocumentsRead, models.DocumentsCreate, models.DocumentsUpdate, models.CommentsCreate)
	base, err := model.Query[models.DocumentRevision]().WhereEq("document_id", doc.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	callTool(client, token, "get_document", map[string]any{argDocument: doc.ID}).
		AssertOK().AssertJSONPath("result.structuredContent.document.latest_revision.id", base.ID)

	callTool(client, token, "update_document", map[string]any{
		argDocument: doc.ID, fieldBaseRevisionID: base.ID, fieldTitle: "Agent title", fieldBody: "Agent body", argTags: []string{"ops"},
	}).AssertOK().AssertJSONMissingPath("result.isError")
	callTool(client, token, "add_comment", map[string]any{argDocument: doc.ID, fieldBody: "Summarised above."}).
		AssertOK().AssertJSONMissingPath("result.isError")

	callTool(client, token, "create_document", map[string]any{fieldTitle: "", fieldBody: "No title"}).
		AssertJSONPath("result.isError", true)
	callTool(client, token, "create_document", map[string]any{fieldTitle: "Agent draft", fieldBody: "Written by an agent"}).
		AssertOK().AssertJSONMissingPath("result.isError")

	client.AssertDatabaseHas("document_revisions", db.Values{fieldDocumentID: doc.ID, fieldUserID: author.ID, fieldTitle: "Agent title"})
	client.AssertDatabaseHas("document_revisions", db.Values{fieldUserID: author.ID, fieldTitle: "Agent draft"})
	client.AssertDatabaseMissing("document_revisions", db.Values{fieldBody: "No title"})
	client.AssertDatabaseHas("comments", db.Values{fieldDocumentID: doc.ID, fieldUserID: author.ID, fieldBody: "Summarised above."})

	callTool(client, token, "update_document", map[string]any{
		argDocument: doc.ID, fieldBaseRevisionID: base.ID, fieldTitle: stale, fieldBody: stale, argTags: []string{},
	}).AssertJSONPath("result.isError", true)
	client.AssertDatabaseMissing("document_revisions", db.Values{fieldTitle: stale})
}

func TestTokensNeverLetAgentsDoMoreThanTheirOwner(t *testing.T) {
	const hijacked = "Hijacked"
	client := tests.New(t)
	user := client.Create(factories.User)
	someoneElses := client.Create(factories.Document)
	token := issueToken(client, user, models.DocumentsRead, models.DocumentsUpdate)

	revision, err := model.Query[models.DocumentRevision]().WhereEq("document_id", someoneElses.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	callTool(client, token, "update_document", map[string]any{
		argDocument: someoneElses.ID, fieldBaseRevisionID: revision.ID, fieldTitle: hijacked, fieldBody: hijacked, argTags: []string{},
	}).AssertOK().AssertJSONPath("result.isError", true)
	client.AssertDatabaseMissing("document_revisions", db.Values{fieldTitle: hijacked})
}

func TestAdminsCanHandTheirPowersToAnAgent(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	comment := client.Create(factories.Comment)
	token := issueToken(client, admin, models.CommentsDelete, models.UsersManage)

	callTool(client, token, "delete_comment", map[string]any{"comment": comment.ID}).
		AssertOK().AssertJSONMissingPath("result.isError")
	callTool(client, token, "create_user", map[string]any{fieldName: "Nora", fieldEmail: "Nora@Example.com", fieldPassword: "password1"}).
		AssertOK().AssertJSONMissingPath("result.isError")
	callTool(client, token, "deactivate_user", map[string]any{"user": admin.ID}).
		AssertJSONPath("result.isError", true)

	client.AssertDatabaseMissing("comments", db.Values{"id": comment.ID, fieldDeletedAt: nil})
	client.AssertDatabaseHas("users", db.Values{fieldEmail: "nora@example.com", "deactivated_at": nil})
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "deactivated_at": nil})
}
