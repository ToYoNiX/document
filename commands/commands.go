// Package commands holds the console commands and the task schedule.
package commands

import laravel "go.laravel.com"

// All lists the console commands.
var All = []laravel.Command{
	&Inspire{},
}
