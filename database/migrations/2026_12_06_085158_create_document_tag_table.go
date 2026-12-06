package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDocumentTagTable links documents and tags many-to-many. The name
// follows the framework's belongs_to_many convention (singular table names,
// sorted alphabetically). Removing a document or a tag removes its links.
func createDocumentTagTable(ctx context.Context) error {
	return schema.Create(ctx, "document_tag", func(table *schema.Blueprint) {
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()
		table.Primary("document_id", "tag_id")
		table.Index("tag_id")
	})
}
