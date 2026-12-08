package actions

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// ErrStaleRevision rejects an edit based on a revision that is no longer the latest.
var ErrStaleRevision = errors.New("documents: edit is based on an old revision")

// DocumentDraft is the title, body and tags of a new document or an edit.
type DocumentDraft struct {
	Title          string   `json:"title"`
	Body           string   `json:"body"`
	Tags           []string `json:"tags"`
	BaseRevisionID int64    `json:"base_revision_id"`
}

// Rules caps the title at 255 characters and a document at 10 tags.
func (f *DocumentDraft) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.Tags, rule.Max(10), rule.Each(rule.Required, rule.Max(50))),
	)
}

// SaveDocument adds a revision by author when the title or body changed and
// replaces the tags, in one transaction. An edit must be based on the latest
// revision: the document row is locked so two writers saving at once can't
// both pass the check. Revision IDs are compared rather than timestamps,
// which lose their microseconds on a round trip through the browser.
func SaveDocument(ctx context.Context, document *models.Document, author int64, f DocumentDraft) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		var latest models.DocumentRevision
		if document.ID == 0 {
			if err := model.Create(ctx, document); err != nil {
				return err
			}
		} else {
			if _, err := model.Query[models.Document]().LockForUpdate().Find(ctx, document.ID); err != nil {
				return err
			}
			var err error
			latest, err = model.Query[models.DocumentRevision]().WhereEq("document_id", document.ID).Latest("id").First(ctx)
			if err != nil {
				return err
			}
			if latest.ID != f.BaseRevisionID {
				return ErrStaleRevision
			}
		}

		if latest.Title != f.Title || latest.Body != f.Body {
			revision := models.DocumentRevision{DocumentID: document.ID, UserID: author, Title: f.Title, Body: f.Body}
			if err := model.Create(ctx, &revision); err != nil {
				return err
			}
			if err := model.Update(ctx, document, db.Values{"updated_at": time.Now()}); err != nil {
				return err
			}
		}

		ids := []int64{}
		for _, name := range f.Tags {
			name = strings.ToLower(strings.TrimSpace(name))
			tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
			if err != nil {
				return err
			}
			if !slices.Contains(ids, tag.ID) {
				ids = append(ids, tag.ID)
			}
		}

		_, err := model.Sync(ctx, document, "tags", ids)

		return err
	})
}

// DeleteDocument hides a document from everyone without removing it.
func DeleteDocument(ctx context.Context, document *models.Document) error {
	return model.Update(ctx, document, db.Values{"deleted_at": date.Now(ctx)})
}
