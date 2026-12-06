package seeders

import (
	"context"

	"go.laravel.com/db"
)

func tags(ctx context.Context) error {
	_, err := db.Table("tags").InsertOrIgnore(ctx,
		db.Values{"name": "backend"},
		db.Values{"name": "frontend"},
		db.Values{"name": "devops"},
	)

	return err
}
