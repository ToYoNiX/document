package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createDocumentRevisionsTable makes revisions the source of a document's
// content: the latest revision is the current version, and rows are never
// updated. Existing documents get their current title and body as revision 1;
// documents.title and documents.body are dropped once nothing reads them.
func createDocumentRevisionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "document_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained()
		table.String("title")
		table.Text("body")
		table.Timestamp("created_at").UseCurrent()
		table.Index("document_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		insert into document_revisions (document_id, user_id, title, body, created_at)
		select id, user_id, title, body, coalesce(updated_at, created_at, now()) from documents order by id`)

	return err
}
