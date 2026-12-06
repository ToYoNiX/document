package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDocumentUserTable holds a document's co-authors. The original author
// stays in documents.user_id and is never listed here.
func createDocumentUserTable(ctx context.Context) error {
	return schema.Create(ctx, "document_user", func(table *schema.Blueprint) {
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained()
		table.Primary("document_id", "user_id")
		table.Index("user_id")
	})
}
