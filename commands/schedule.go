package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule registers the recurring tasks.
func Schedule(_ context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
}
