// Package mcp lets people's agents work in the app over the Model Context
// Protocol. Agents authenticate with their owner's access token and act as
// that person: they see only the tools the token grants, and every tool runs
// the same policies and actions as the web app.
package mcp

import (
	"context"
	"errors"
	"net/http"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.laravel.com/validation"

	"app/models"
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
			tool.add(server)
		}
	}

	return server
}

var tools = []tool{
	listDocuments, getDocument, listRevisions, createDocument, updateDocument, deleteDocument,
	addComment, editComment, deleteComment,
	addCoAuthor, removeCoAuthor,
	listUsers, createUser, deactivateUser, reactivateUser,
}

type tool struct {
	permission models.Permission
	add        func(server *sdk.Server)
}

func newTool[In any](permission models.Permission, name, description string, handle func(ctx context.Context, in In) (any, error)) tool {
	return tool{permission, func(server *sdk.Server) {
		sdk.AddTool(server, &sdk.Tool{Name: name, Description: description},
			func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
				out, err := handle(ctx, in)

				return nil, out, err
			})
	}}
}

// validate runs a form's rules and reports failures as one readable error,
// since an agent reads the message rather than a form.
func validate[S any](ctx context.Context, form *S) error {
	failed, err := validation.Validate(ctx, form)
	if err != nil || len(failed) == 0 {
		return err
	}

	var messages []string
	for _, fieldMessages := range failed.All() {
		messages = append(messages, fieldMessages...)
	}

	return errors.New(strings.Join(messages, " "))
}
