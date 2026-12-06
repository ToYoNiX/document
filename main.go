// Document records why things were built and why decisions were made. Run it
// with no arguments to serve the app, or with a console command such as migrate.
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
