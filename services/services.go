// Package services builds the app's own services from the environment.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds the app's own services. Handlers get them through From.
type Services struct {
	Admin Admin
}

// Admin is the account the admin seeder creates. There is no sign-up, so
// this is how the first user gets in.
type Admin struct {
	Name     string
	Email    string
	Password string
}

// New builds the services from environment variables.
func New(env *config.Env, _ *laravel.App) Services {
	return Services{
		Admin: Admin{
			Name:     env.String("ADMIN_NAME", "Admin"),
			Email:    env.String("ADMIN_EMAIL", ""),
			Password: env.String("ADMIN_PASSWORD", ""),
		},
	}
}

// From returns the app's services.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
