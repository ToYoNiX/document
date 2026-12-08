package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// NewUser is the form for creating an account.
type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

// Rules requires a name, an unused email and a password of at least 8 characters.
func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

// CreateUser creates an account with a hashed password.
func CreateUser(ctx context.Context, f NewUser) (models.User, error) {
	password, err := hash.Make(ctx, f.Password)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{Name: f.Name, Email: f.Email, Password: password, IsAdmin: f.IsAdmin}

	return user, model.Create(ctx, &user)
}

// SetDeactivated stops or restores user's ability to log in.
func SetDeactivated(ctx context.Context, user *models.User, deactivated bool) error {
	var at *time.Time
	if deactivated {
		at = new(date.Now(ctx))
	}

	return model.Update(ctx, user, db.Values{"deactivated_at": at})
}
