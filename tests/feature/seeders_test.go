package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func withAdminEnv(email, password string) laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"ADMIN_NAME":     "Root",
		"ADMIN_EMAIL":    email,
		"ADMIN_PASSWORD": password,
	})
}

func TestTheAdminSeederCreatesAnAdminFromTheEnvironment(t *testing.T) {
	client := tests.New(t, withAdminEnv("root@example.com", "s3cret-pass"))

	client.Seed("admin")

	admin, err := model.Query[models.User]().Where(fieldEmail, "=", "root@example.com").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !admin.IsAdmin || admin.Name != "Root" {
		t.Fatalf("got name %q is_admin %v, want Root and true", admin.Name, admin.IsAdmin)
	}
	if !hash.Check("s3cret-pass", admin.Password) {
		t.Fatal("password was not stored as a hash of ADMIN_PASSWORD")
	}
}

func TestReseedingTheAdminKeepsTheExistingAccount(t *testing.T) {
	client := tests.New(t, withAdminEnv("root@example.com", "s3cret-pass"))
	client.Seed("admin")
	before, _ := model.Query[models.User]().Where(fieldEmail, "=", "root@example.com").Sole(client.Context())

	client.Seed("admin")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": before.ID, fieldPassword: before.Password})
}

func TestTheAdminSeederRefusesToRunWithoutCredentials(t *testing.T) {
	client := tests.New(t, withAdminEnv("", ""))

	if err := runSeeder(client.Context(), "admin"); err == nil {
		t.Fatal("expected an error naming ADMIN_EMAIL and ADMIN_PASSWORD")
	}
	client.AssertDatabaseCount("users", 0)
}

func TestTheTagsSeederCanRunTwice(t *testing.T) {
	client := tests.New(t)

	client.Seed("tags").Seed("tags")

	client.AssertDatabaseCount("tags", 3)
	client.AssertDatabaseHas("tags", db.Values{fieldName: "devops"})
}

func TestSeededTagsAreSharedWithEveryPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Seed("tags")

	client.ActingAs(&user).Get("/documents/create").AssertOK().AssertInertia("Documents/Create").AssertProp("tags.0.name", "backend")
}

func runSeeder(ctx context.Context, name string) error {
	for _, s := range seeders.All {
		if s.Name == name {
			return s.Run(ctx)
		}
	}
	panic("no seeder named " + name)
}
