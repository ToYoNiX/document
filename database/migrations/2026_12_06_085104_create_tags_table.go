package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTagsTable stores labels such as devops, frontend and backend. Tags are shared:
// many documents can carry the same tag (see the document_tag join table).
func createTagsTable(ctx context.Context) error {
	return schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(50).Unique()
		table.Timestamps()
	})
}
