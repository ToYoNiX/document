package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

// Channels authorizes the private broadcast channels.
func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
