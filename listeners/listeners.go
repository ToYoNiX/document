// Package listeners reacts to the app's events.
package listeners

import laravel "go.laravel.com"

// All registers each listener for the event it handles.
var All = []laravel.Listener{
	laravel.Listen(HandleExample),
}
