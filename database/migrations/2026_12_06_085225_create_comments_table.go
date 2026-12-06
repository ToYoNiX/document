package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCommentsTable stores threaded discussion under a document. A comment
// with a null parent_id is top level; otherwise it replies to parent_id.
//
// Deleting a document removes its comments, and deleting a comment removes its
// replies. Like documents, user_id has no ON DELETE action so authors can't be
// deleted out from under their comments.
func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained()
		table.ForeignID("parent_id").Nullable().References("comments").CascadeOnDelete()
		table.Text("body")
		table.Timestamps()
		table.Index("document_id")
		table.Index("user_id")
		table.Index("parent_id")
	})
}
