package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestOnlyAdminsCanManageUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/users").AssertForbidden()
	client.ActingAs(&user).Post("/users", url.Values{
		fieldName: {"Eve"}, fieldEmail: {"eve@example.com"}, fieldPassword: {newPassword},
	}).AssertForbidden()

	client.AssertDatabaseMissing("users", db.Values{fieldEmail: "eve@example.com"})
}

func TestAdminsCanCreateUsersWhoCanThenLogIn(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Get("/users").AssertOK().AssertInertia("Users/Index").AssertProp("users.0.email", admin.Email)
	client.ActingAs(&admin).Post("/users", url.Values{
		fieldName: {"Sam"}, fieldEmail: {"Sam@Example.com"}, fieldPassword: {newPassword}, "is_admin": {"true"},
	}).AssertRedirect("/users")

	client.AssertDatabaseHas("users", db.Values{fieldEmail: "sam@example.com", "is_admin": true})

	client.Post("/logout", nil)
	client.Post("/login", url.Values{fieldEmail: {"sam@example.com"}, fieldPassword: {newPassword}}).AssertAuthenticated()
}

func TestNewUsersAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).From("/users").Post("/users", url.Values{
		fieldName: {""}, fieldEmail: {admin.Email}, fieldPassword: {"short"},
	}).AssertRedirectBackWithErrors(fieldName, fieldEmail, fieldPassword)
}
