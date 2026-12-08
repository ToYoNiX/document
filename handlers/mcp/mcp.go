// Package mcp lets people's agents use the app over the Model Context
// Protocol. To the app an agent is just its owner with a different interface:
// each tool sends a request to one of the app's own routes as that person, so
// the same middleware, validation, and policies decide what happens.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.laravel.com/auth"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
)

// Handler serves MCP over stateless streamable HTTP, building each request a
// server with only the tools the caller's token grants.
func Handler() http.Handler {
	return sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server {
		return server(models.CurrentUser(r.Context()))
	}, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
}

func server(user *models.User) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: "document", Version: "1.0.0"}, nil)
	for _, tool := range tools {
		if user.Token.Grants(tool.permission) {
			server.AddTool(&sdk.Tool{Name: tool.name, Description: tool.description, InputSchema: tool.schema()}, tool.call)
		}
	}

	return server
}

// tool is one of the app's named routes offered to agents. Arguments named
// like one of the route's parameters fill it in; the rest are the request's
// input.
type tool struct {
	name        string
	description string
	permission  models.Permission
	method      string
	route       string
	params      []param
}

type param struct {
	name        string
	kind        string
	description string
	required    bool
}

// The JSON Schema types of tool arguments.
const (
	integer = "integer"
	text    = "string"
	list    = "array"
	boolean = "boolean"
)

var (
	documentParam = param{"document", integer, "the document's id", true}
	commentParam  = param{"comment", integer, "the comment's id", true}
	userParam     = param{"user", integer, "the user's id", true}
	titleParam    = param{"title", text, "", true}
	bodyParam     = param{"body", text, "Markdown", true}
	tagsParam     = param{"tags", list, "the full list of tag names, up to 10; new ones are created", false}
)

var tools = []tool{
	{"list_documents", "List documents, recently changed first, 20 per page.",
		models.DocumentsRead, http.MethodGet, "documents.index", []param{
			{"tag", text, "only documents with this tag", false},
			{"page", integer, "page number, from 1", false},
		}},
	{"get_document", "Read a document: its latest revision (whose id is the base_revision_id for update_document), tags, authors, comments, and, for its author, the people who can be added as co-authors.",
		models.DocumentsRead, http.MethodGet, "documents.show", []param{documentParam}},
	{"list_revisions", "List every saved revision of a document, newest first.",
		models.DocumentsRead, http.MethodGet, "documents.revisions", []param{documentParam}},
	{"create_document", "Write a new document. You become its author.",
		models.DocumentsCreate, http.MethodPost, "documents.store", []param{titleParam, bodyParam, tagsParam}},
	{"update_document", "Save a new revision of a document you author or co-author. Fails if someone saved a newer revision since base_revision_id.",
		models.DocumentsUpdate, http.MethodPut, "documents.update", []param{
			documentParam,
			{"base_revision_id", integer, "the id of the latest revision, from get_document", true},
			titleParam, bodyParam, tagsParam,
		}},
	{"delete_document", "Delete a document for everyone.",
		models.DocumentsDelete, http.MethodDelete, "documents.destroy", []param{documentParam}},
	{"add_comment", "Comment on a document, or reply to one of its comments.",
		models.CommentsCreate, http.MethodPost, "documents.comments.store", []param{
			documentParam, bodyParam,
			{"parent_id", integer, "the comment to reply to", false},
		}},
	{"edit_comment", "Rewrite one of your own comments. It shows as edited.",
		models.CommentsUpdate, http.MethodPut, "comments.update", []param{commentParam, bodyParam}},
	{"delete_comment", "Delete a comment. Its replies stay, under a [deleted] placeholder.",
		models.CommentsDelete, http.MethodDelete, "comments.destroy", []param{commentParam}},
	{"add_co_author", "Let someone edit a document you wrote. get_document lists who can be added.",
		models.CoAuthorsManage, http.MethodPost, "documents.co-authors.store", []param{
			documentParam,
			{"user_id", integer, "the id of the person to add", true},
		}},
	{"remove_co_author", "Stop a co-author from editing a document you wrote.",
		models.CoAuthorsManage, http.MethodDelete, "documents.co-authors.destroy", []param{documentParam, userParam}},
	{"list_users", "List every account, deactivated ones included.",
		models.UsersManage, http.MethodGet, "users.index", nil},
	{"create_user", "Create an account. There is no sign-up, so this is how people join.",
		models.UsersManage, http.MethodPost, "users.store", []param{
			{"name", text, "", true},
			{"email", text, "", true},
			{"password", text, "a temporary password of at least 8 characters", true},
			{"is_admin", boolean, "", false},
		}},
	{"deactivate_user", "Stop someone from logging in. Everything they wrote stays.",
		models.UsersManage, http.MethodPost, "users.deactivate", []param{userParam}},
	{"reactivate_user", "Let a deactivated person log in again.",
		models.UsersManage, http.MethodDelete, "users.reactivate", []param{userParam}},
}

func (t tool) schema() map[string]any {
	properties := map[string]any{}
	required := []string{}
	for _, p := range t.params {
		property := typed(p.kind)
		if p.kind == list {
			property["items"] = typed(text)
		}
		if p.description != "" {
			property["description"] = p.description
		}
		properties[p.name] = property
		if p.required {
			required = append(required, p.name)
		}
	}

	schema := typed("object")
	schema["properties"], schema["required"] = properties, required

	return schema
}

func typed(kind string) map[string]any {
	return map[string]any{"type": kind}
}

func (t tool) call(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
	input := map[string]any{}
	if len(req.Params.Arguments) > 0 {
		decoder := json.NewDecoder(bytes.NewReader(req.Params.Arguments))
		decoder.UseNumber()
		if err := decoder.Decode(&input); err != nil {
			return failed(err), nil
		}
	}

	target, input, err := t.request(ctx, input)
	if err != nil {
		return failed(err), nil
	}

	props, err := visit(ctx, t.method, target, input)
	if err != nil {
		return failed(err), nil
	}

	text, err := json.Marshal(props)
	if err != nil {
		return nil, err
	}

	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(text)}}, StructuredContent: props}, nil
}

// request builds the tool's URL from its route. The route takes the
// arguments that name its parameters and puts the rest in the query string,
// which is where a GET wants them; anything else sends them as its body.
func (t tool) request(ctx context.Context, input map[string]any) (string, map[string]any, error) {
	target, err := urls.Route(ctx, t.route, urls.Params(input))
	if err != nil || t.method == http.MethodGet {
		return target, nil, err
	}

	link, err := url.Parse(target)
	if err != nil {
		return "", nil, err
	}
	query := link.Query()
	for name := range input {
		if !query.Has(name) && !query.Has(name+"[]") {
			delete(input, name)
		}
	}
	link.RawQuery = ""

	return link.String(), input, nil
}

func failed(err error) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: err.Error()}}, IsError: true}
}

// inertiaVersion is the asset version the app last asked for. Inertia turns
// away visits with an old version, so a visit adopts the new one and retries.
var inertiaVersion atomic.Pointer[string]

// visit sends a request through the app's own routes as the agent's owner,
// follows redirects as a browser would, and returns the page's props.
func visit(ctx context.Context, method, target string, input map[string]any) (map[string]any, error) {
	ctx = auth.WithUser(ctx, models.CurrentUser(ctx))

	for range 5 {
		res, err := send(ctx, method, target, input)
		if err != nil {
			return nil, err
		}

		switch version := res.Header().Get("X-Inertia-Version"); {
		case res.Code == http.StatusConflict && version != "":
			inertiaVersion.Store(&version)
		case res.Code >= 300 && res.Code < 400:
			method, target, input = http.MethodGet, res.Header().Get("Location"), nil
		case res.Code >= 400:
			return nil, failure(res)
		default:
			var page struct {
				Props map[string]any `json:"props"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
				return nil, fmt.Errorf("mcp: %s didn't answer with a page: %w", target, err)
			}
			delete(page.Props, "head")
			delete(page.Props, "errors")

			return page.Props, nil
		}
	}

	return nil, fmt.Errorf("mcp: %s kept redirecting", target)
}

func send(ctx context.Context, method, target string, input map[string]any) (*httptest.ResponseRecorder, error) {
	var body io.Reader = http.NoBody
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Inertia", "true")
	if version := inertiaVersion.Load(); version != nil {
		req.Header.Set("X-Inertia-Version", *version)
	}
	// The app is calling itself, which the CSRF check accepts as it does a
	// browser's same-origin form...
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	res := httptest.NewRecorder()
	services.From(ctx).App.ServeHTTP(res, req)

	return res, nil
}

// failure turns an error response into the message an agent reads: every
// validation error, or else the error's message.
func failure(res *httptest.ResponseRecorder) error {
	var answer struct {
		Message string              `json:"message"`
		Errors  map[string][]string `json:"errors"`
	}
	if json.Unmarshal(res.Body.Bytes(), &answer) != nil || answer.Message == "" {
		answer.Message = http.StatusText(res.Code)
	}

	if len(answer.Errors) == 0 {
		return errors.New(answer.Message)
	}

	var messages []string
	for _, fieldMessages := range answer.Errors {
		messages = append(messages, fieldMessages...)
	}

	return errors.New(strings.Join(messages, " "))
}
