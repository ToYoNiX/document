package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "admin", Run: admin},
	{Name: "tags", Run: tags},
}
