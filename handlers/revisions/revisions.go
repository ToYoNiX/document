package revisions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	document, err := model.FromRoute[models.Document](r, "document")
	if err != nil {
		return web.Fail(err)
	}

	revisions, err := model.Query[models.DocumentRevision]().
		WhereEq("document_id", document.ID).
		With("user").
		Latest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/History", inertia.Props{"document": document, "revisions": revisions})
}
