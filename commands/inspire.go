package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/inspiring"
)

// Inspire prints an inspiring quote.
type Inspire struct{}

// Name is what the command is called on the command line.
func (*Inspire) Name() string { return "inspire" }

// Description is shown in the command list.
func (*Inspire) Description() string { return "Display an inspiring quote" }

// Run prints the quote.
func (*Inspire) Run(_ context.Context, c *console.Console) error {
	c.Line(inspiring.Quote())

	return nil
}
