package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addLifecycleColumns replaces deletes with markers so nothing is lost:
// deactivated users can't log in but stay credited, deleted documents are
// hidden, and deleted comments become "[deleted]" with their replies intact.
func addLifecycleColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("deactivated_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "documents", func(table *schema.Blueprint) {
		table.Timestamp("deleted_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "comments", func(table *schema.Blueprint) {
		table.Timestamp("edited_at").Nullable()
		table.Timestamp("deleted_at").Nullable()
	})
}
