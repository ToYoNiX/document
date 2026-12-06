package seeders

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// admin leaves an existing account untouched so re-seeding never resets a
// password the admin has since changed.
func admin(ctx context.Context) error {
	cfg := services.From(ctx).Admin
	if cfg.Email == "" || cfg.Password == "" {
		return errors.New("seeders: set ADMIN_EMAIL and ADMIN_PASSWORD to create the admin account")
	}

	password, err := hash.Make(ctx, cfg.Password)
	if err != nil {
		return err
	}

	_, _, err = model.FirstOrCreate[models.User](ctx,
		db.Values{"email": cfg.Email},
		db.Values{"name": cfg.Name, "password": password, "is_admin": true},
	)

	return err
}
