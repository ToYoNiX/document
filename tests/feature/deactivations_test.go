package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func deactivate(t *testing.T, ctx context.Context, user *models.User) {
	if err := model.Update(ctx, user, db.Values{"deactivated_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
}

func deactivationURL(user models.User) string {
	return fmt.Sprintf("/users/%d/deactivation", user.ID)
}

func TestAnAdminCanDeactivateAndReactivateAUser(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	user := client.Create(factories.User)
	login := url.Values{"email": {user.Email}, "password": {"password"}}

	client.ActingAs(&admin).Post(deactivationURL(user), nil).AssertRedirect("/users")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "deactivated_at": nil})
	client.Post("/logout", nil)
	client.From("/login").Post("/login", login).AssertRedirectBackWithErrors("email").AssertGuest()

	client.ActingAs(&admin).Delete(deactivationURL(user)).AssertRedirect("/users")
	client.Post("/logout", nil)
	client.Post("/login", login).AssertAuthenticated()
}

func TestADeactivatedUserIsLoggedOutOnTheirNextRequest(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	deactivate(t, client.Context(), &user)

	client.Get("/documents").AssertRedirect("/login")
}

func TestAdminsCannotDeactivateThemselves(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Post(deactivationURL(admin), nil).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "deactivated_at": nil})
}

func TestOnlyAdminsCanDeactivateUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).Post(deactivationURL(other), nil).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "deactivated_at": nil})
}

func TestADeactivatedAuthorStaysCreditedOnTheirDocuments(t *testing.T) {
	client := tests.New(t)
	reader := client.Create(factories.User)
	former := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", former))
	deactivate(t, client.Context(), &former)

	client.ActingAs(&reader).Get(documentURL(doc)).AssertOK().AssertProp("document.user.id", former.ID)
}
