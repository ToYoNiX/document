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

func deactivate(ctx context.Context, t *testing.T, user *models.User) {
	if err := model.Update(ctx, user, db.Values{fieldDeactivatedAt: time.Now()}); err != nil {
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
	login := url.Values{fieldEmail: {user.Email}, fieldPassword: {factoryPassword}}

	client.ActingAs(&admin).Post(deactivationURL(user), nil).AssertRedirect("/users")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, fieldDeactivatedAt: nil})
	client.Post("/logout", nil)
	client.From("/login").Post("/login", login).AssertRedirectBackWithErrors(fieldEmail).AssertGuest()

	client.ActingAs(&admin).Delete(deactivationURL(user)).AssertRedirect("/users")
	client.Post("/logout", nil)
	client.Post("/login", login).AssertAuthenticated()
}

func TestADeactivatedUserIsLoggedOutOnTheirNextRequest(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{fieldEmail: {user.Email}, fieldPassword: {factoryPassword}}).AssertAuthenticated()

	deactivate(client.Context(), t, &user)

	client.Get("/documents").AssertRedirect("/login")
}

func TestAdminsCannotDeactivateThemselves(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Post(deactivationURL(admin), nil).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, fieldDeactivatedAt: nil})
}

func TestOnlyAdminsCanDeactivateUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).Post(deactivationURL(other), nil).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, fieldDeactivatedAt: nil})
}

func TestADeactivatedAuthorStaysCreditedOnTheirDocuments(t *testing.T) {
	client := tests.New(t)
	reader := client.Create(factories.User)
	former := client.Create(factories.User)
	doc := client.Create(factories.Document.For("user", former))
	deactivate(client.Context(), t, &former)

	client.ActingAs(&reader).Get(documentURL(doc)).AssertOK().AssertProp("document.user.id", former.ID)
}
