// Package seeders fills in what a new database needs: the admin account and
// the starting tags.
package seeders

import laravel "go.laravel.com"

// All lists the seeders db:seed runs.
var All = []laravel.Seeder{
	{Name: "admin", Run: admin},
	{Name: "tags", Run: tags},
}
