package seeders

import (
	"context"
	"time"

	"go.laravel.com/db"
)

func tags(ctx context.Context) error {
	now := time.Now()

	_, err := db.Table("tags").InsertOrIgnore(ctx,
		db.Values{"name": "backend", "created_at": now, "updated_at": now},
		db.Values{"name": "frontend", "created_at": now, "updated_at": now},
		db.Values{"name": "devops", "created_at": now, "updated_at": now},
	)

	return err
}
