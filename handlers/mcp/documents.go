package mcp

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/actions"
	"app/models"
)

type documentRef struct {
	DocumentID int64 `json:"document_id"`
}

type listing struct {
	Tag  string `json:"tag,omitempty" jsonschema:"only documents with this tag"`
	Page int    `json:"page,omitempty" jsonschema:"page number, starting at 1; 20 documents per page"`
}

var listDocuments = newTool(models.DocumentsRead, "list_documents",
	"List documents, recently changed first. Bodies are left out; read one with get_document.",
	func(ctx context.Context, in listing) (any, error) {
		documents, err := models.Listing(in.Tag).Paginate(ctx, pagination.Page{Number: max(in.Page, 1), Size: 20})
		if err != nil {
			return nil, err
		}

		items := documents.Items()
		for i := range items {
			if items[i].LatestRevision != nil {
				items[i].LatestRevision.Body = ""
			}
		}

		return map[string]any{
			"documents": items, "page": documents.CurrentPage(), "last_page": documents.LastPage(), "total": documents.Total(),
		}, nil
	})

var getDocument = newTool(models.DocumentsRead, "get_document",
	"Read a document: its latest revision (whose id is the base_revision_id for update_document), tags, authors, and comment thread.",
	func(ctx context.Context, in documentRef) (any, error) {
		document, err := models.FindDocument(ctx, in.DocumentID)
		if err != nil {
			return nil, err
		}

		if err := model.Load(ctx, &document, "user", "co_authors", "tags", "latest_revision.user"); err != nil {
			return nil, err
		}

		comments, err := models.Thread(ctx, &document)
		if err != nil {
			return nil, err
		}

		return map[string]any{"document": document, "comments": comments}, nil
	})

var listRevisions = newTool(models.DocumentsRead, "list_revisions",
	"List every saved revision of a document, newest first.",
	func(ctx context.Context, in documentRef) (any, error) {
		document, err := models.FindDocument(ctx, in.DocumentID)
		if err != nil {
			return nil, err
		}

		revisions, err := model.Query[models.DocumentRevision]().WhereEq("document_id", document.ID).With("user").Latest("id").Get(ctx)
		if err != nil {
			return nil, err
		}

		return map[string]any{"revisions": revisions}, nil
	})

type newDocument struct {
	Title string   `json:"title"`
	Body  string   `json:"body" jsonschema:"Markdown"`
	Tags  []string `json:"tags,omitempty" jsonschema:"up to 10 tag names; new ones are created"`
}

var createDocument = newTool(models.DocumentsCreate, "create_document",
	"Write a new document. You become its author.",
	func(ctx context.Context, in newDocument) (any, error) {
		draft := actions.DocumentDraft{Title: in.Title, Body: in.Body, Tags: in.Tags}
		if err := validate(ctx, &draft); err != nil {
			return nil, err
		}

		document := models.Document{UserID: models.CurrentUser(ctx).ID}
		if err := actions.SaveDocument(ctx, &document, document.UserID, draft); err != nil {
			return nil, err
		}

		return document, nil
	})

type documentEdit struct {
	DocumentID     int64    `json:"document_id"`
	BaseRevisionID int64    `json:"base_revision_id" jsonschema:"id of the latest revision you read with get_document"`
	Title          string   `json:"title"`
	Body           string   `json:"body" jsonschema:"Markdown"`
	Tags           []string `json:"tags" jsonschema:"the full list of tags, replacing the current ones"`
}

var updateDocument = newTool(models.DocumentsUpdate, "update_document",
	"Save a new revision of a document you author or co-author. Fails if someone saved a newer revision since base_revision_id.",
	func(ctx context.Context, in documentEdit) (any, error) {
		document, err := models.FindDocument(ctx, in.DocumentID)
		if err != nil {
			return nil, err
		}

		if err := auth.Authorize(ctx, models.UpdateDocument(&document)); err != nil {
			return nil, err
		}

		draft := actions.DocumentDraft{Title: in.Title, Body: in.Body, Tags: in.Tags, BaseRevisionID: in.BaseRevisionID}
		if err := validate(ctx, &draft); err != nil {
			return nil, err
		}

		err = actions.SaveDocument(ctx, &document, models.CurrentUser(ctx).ID, draft)
		if errors.Is(err, actions.ErrStaleRevision) {
			return nil, errors.New("someone saved a newer revision: read the document again with get_document, then reapply your changes")
		}
		if err != nil {
			return nil, err
		}

		return document, nil
	})

var deleteDocument = newTool(models.DocumentsDelete, "delete_document",
	"Delete a document. It disappears for everyone.",
	func(ctx context.Context, in documentRef) (any, error) {
		document, err := models.FindDocument(ctx, in.DocumentID)
		if err != nil {
			return nil, err
		}

		if err := auth.Authorize(ctx, models.DeleteDocument()); err != nil {
			return nil, err
		}

		return map[string]bool{"deleted": true}, actions.DeleteDocument(ctx, &document)
	})

type coAuthor struct {
	DocumentID int64  `json:"document_id"`
	Email      string `json:"email" jsonschema:"the co-author's email address"`
}

var addCoAuthor = newTool(models.CoAuthorsManage, "add_co_author",
	"Let another person edit a document you wrote.",
	func(ctx context.Context, in coAuthor) (any, error) {
		document, user, err := coAuthorship(ctx, in)
		if err != nil {
			return nil, err
		}

		return map[string]bool{"added": true}, actions.AddCoAuthor(ctx, &document, &user)
	})

var removeCoAuthor = newTool(models.CoAuthorsManage, "remove_co_author",
	"Stop a co-author from editing a document you wrote.",
	func(ctx context.Context, in coAuthor) (any, error) {
		document, user, err := coAuthorship(ctx, in)
		if err != nil {
			return nil, err
		}

		_, err = model.Detach(ctx, &document, "co_authors", user.ID)

		return map[string]bool{"removed": true}, err
	})

func coAuthorship(ctx context.Context, in coAuthor) (models.Document, models.User, error) {
	document, err := models.FindDocument(ctx, in.DocumentID)
	if err != nil {
		return document, models.User{}, err
	}

	if err := auth.Authorize(ctx, models.ManageCoAuthors(&document)); err != nil {
		return document, models.User{}, err
	}

	user, err := model.Query[models.User]().WhereEq("email", in.Email).First(ctx)

	return document, user, err
}
