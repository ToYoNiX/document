package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

func tags(ctx context.Context) error {
	now := date.Now(ctx)
	names := []string{"backend", "frontend", "devops"}
	rows := make([]db.Values, 0, len(names))
	for _, name := range names {
		rows = append(rows, db.Values{"name": name, "created_at": now, "updated_at": now})
	}

	_, err := db.Table("tags").InsertOrIgnore(ctx, rows...)

	return err
}
