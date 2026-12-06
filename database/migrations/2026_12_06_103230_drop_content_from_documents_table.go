package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropContentFromDocumentsTable removes the columns that document_revisions
// replaced; their contents were copied into each document's first revision.
func dropContentFromDocumentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "documents", func(table *schema.Blueprint) {
		table.DropColumn("title")
		table.DropColumn("body")
	})
}
