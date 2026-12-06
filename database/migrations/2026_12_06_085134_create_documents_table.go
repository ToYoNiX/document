package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createDocumentsTable stores decision records. The body is plain Markdown.
//
// user_id has no ON DELETE action, so Postgres refuses to delete a user who
// still has documents. The point of the app is that decisions outlive the
// people who made them.
func createDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained()
		table.String("title")
		table.Text("body")
		table.Timestamps()
		table.Index("user_id")
	})
}
