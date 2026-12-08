package listeners

import (
	"context"
	"log/slog"

	"app/events"
)

// HandleExample logs each ExampleEvent.
func HandleExample(ctx context.Context, e events.ExampleEvent) error {
	slog.InfoContext(ctx, "Example event received", "id", e.ID)

	return nil
}
