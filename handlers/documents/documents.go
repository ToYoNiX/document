// Package documents lists, shows, writes and deletes documents.
package documents

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Filter narrows the document list to one tag.
type Filter struct {
	Tag string `json:"tag"`
}

// Index lists documents, most recently updated first, 20 to a page.
func Index(r *web.Request) *web.Response {
	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}

	documents, err := models.Listing(filter.Tag).Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Index", inertia.Props{
		"documents": documents,
		"filter":    filter,
	})
}

// Show renders a document with its comment thread and what the viewer may do.
func Show(r *web.Request) *web.Response {
	document, err := models.DocumentFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &document, "user", "co_authors", "tags", "latest_revision.user"); err != nil {
		return web.Fail(err)
	}

	comments, err := models.Thread(r, &document)
	if err != nil {
		return web.Fail(err)
	}

	canEdit, err := auth.Can(r, models.UpdateDocument(&document))
	if err != nil {
		return web.Fail(err)
	}

	canManageCoAuthors, err := auth.Can(r, models.ManageCoAuthors(&document))
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"document":           document,
		"comments":           comments,
		"canEdit":            canEdit,
		"canManageCoAuthors": canManageCoAuthors,
	}

	if canManageCoAuthors {
		candidates, err := model.Query[models.User]().
			WhereNull("deactivated_at").
			Where("id", "!=", document.UserID).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["coAuthorCandidates"] = candidates
	}

	return inertia.Render("Documents/Show", props)
}

// Create renders the new-document form.
func Create(_ *web.Request) *web.Response {
	return inertia.Render("Documents/Create")
}

// Store creates a document with its first revision.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DocumentDraft]()
	if err != nil {
		return web.Fail(err)
	}

	author := models.CurrentUser(r).ID
	document := models.Document{UserID: author}
	if err := actions.SaveDocument(r, &document, author, form); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

// Edit renders the edit form for the author or a co-author.
func Edit(r *web.Request) *web.Response {
	document, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &document, "tags", "latest_revision"); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Edit", inertia.Props{"document": document})
}

// Update saves a new revision. Edits based on an old revision are rejected.
func Update(r *web.Request) *web.Response {
	document, err := editable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.DocumentDraft]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.SaveDocument(r, &document, models.CurrentUser(r).ID, form)
	if errors.Is(err, actions.ErrStaleRevision) {
		return web.Invalid("base_revision_id", "Someone saved a newer version while you were editing. Reload to see it, then reapply your changes.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.show", "document", &document)
}

func editable(r *web.Request) (models.Document, error) {
	document, err := models.DocumentFromRoute(r)
	if err != nil {
		return document, err
	}

	return document, auth.Authorize(r, models.UpdateDocument(&document))
}

// Destroy hides a document from everyone. Only admins can.
func Destroy(r *web.Request) *web.Response {
	document, err := models.DocumentFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteDocument()); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteDocument(r, &document); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("documents.index")
}
