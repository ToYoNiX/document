package documents

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filter struct {
	Tag string `json:"tag"`
}

func Index(r *web.Request) *web.Response {
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Document]().With("user", "tags").Latest("updated_at").Latest("id")
	if filter.Tag != "" {
		query = query.WhereRelationEq("tags", "name", filter.Tag)
	}

	documents, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	tags, err := model.Query[models.Tag]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Index", inertia.Props{
		"documents": documents,
		"tags":      tags,
		"filter":    filter,
	})
}

func Show(r *web.Request) *web.Response {
	document, err := model.FromRoute[models.Document](r, "document")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &document, "user", "tags"); err != nil {
		return web.Fail(err)
	}

	// The whole thread comes back flat, oldest first; the page nests replies by parent_id.
	comments, err := model.Query[models.Comment]().
		WhereEq("document_id", document.ID).
		With("user").
		OrderBy("created_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canEdit, err := auth.Can(r, models.UpdateDocument(&document))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Show", inertia.Props{
		"document": document,
		"comments": comments,
		"canEdit":  canEdit,
	})
}
