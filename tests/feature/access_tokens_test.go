package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// aWeek is the expiry most tests' tokens use.
const aWeek = "week"

// issueToken creates a token through the page people use and returns the
// plain token, which only the page right after creating it shows.
func issueToken(client *laraveltest.Client, user models.User, permissions ...models.Permission) string {
	form := url.Values{fieldName: {"Claude"}, fieldExpiry: {aWeek}}
	for _, permission := range permissions {
		form.Add("permissions[]", string(permission))
	}
	return client.ActingAs(&user).Post("/access-tokens", form).AssertRedirect("/access-tokens").Flash[string]("token")
}

func TestPeopleCreateTokensThatAreShownOnceAndStoredHashed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token := issueToken(client, user, models.DocumentsRead, models.DocumentsUpdate)

	if !strings.HasPrefix(token, "doc_") {
		t.Fatalf("got token %q, want a doc_ prefix", token)
	}
	client.AssertDatabaseMissing("access_tokens", db.Values{"token_hash": token})
	saved, err := model.Query[models.AccessToken]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saved.UserID != user.ID || !saved.Grants(models.DocumentsUpdate) || saved.Grants(models.DocumentsCreate) {
		t.Fatalf("got %+v, want %s's token granting only what they ticked", saved, user.Name)
	}
	client.ActingAs(&user).Get("/access-tokens").AssertFlashMissing("token")
}

func TestTokensCanOnlyGrantWhatTheirOwnerCanDo(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&member).From("/access-tokens").Post("/access-tokens", url.Values{
		fieldName: {"Claude"}, fieldExpiry: {aWeek}, "permissions[]": {string(models.DocumentsRead), string(models.UsersManage)},
	}).AssertRedirectBackWithErrors("permissions.1")
	client.ActingAs(&member).From("/access-tokens").Post("/access-tokens", url.Values{fieldName: {""}, fieldExpiry: {"forever"}}).
		AssertRedirectBackWithErrors("name", "permissions", fieldExpiry)
	client.AssertDatabaseEmpty("access_tokens")

	client.ActingAs(&member).Get("/access-tokens").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Missing("permissions.6").Etc()
	})
	client.ActingAs(&admin).Get("/access-tokens").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("permissions.8.permission", string(models.UsersManage)).Etc()
	})
}

func TestTokensExpireAfterTheChosenPeriodOrNever(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	now := time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC)
	client.TravelTo(now)

	for _, expiry := range []string{"day", aWeek, "month", "never"} {
		client.ActingAs(&user).Post("/access-tokens", url.Values{
			fieldName: {expiry}, fieldExpiry: {expiry}, "permissions[]": {string(models.DocumentsRead)},
		}).AssertRedirect("/access-tokens")
	}

	want := map[string]*time.Time{
		"day": new(now.AddDate(0, 0, 1)), aWeek: new(now.AddDate(0, 0, 7)), "month": new(now.AddDate(0, 1, 0)), "never": nil,
	}
	for name, expiresAt := range want {
		client.AssertDatabaseHas("access_tokens", db.Values{fieldName: name, "expires_at": expiresAt})
	}
}

func TestPeopleRevokeOnlyTheirOwnTokens(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User.State(factories.Admin))
	issueToken(client, owner, models.DocumentsRead)
	token, err := model.Query[models.AccessToken]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tokenURL := fmt.Sprintf("/access-tokens/%d", token.ID)

	client.ActingAs(&other).Delete(tokenURL).AssertNotFound()
	client.AssertDatabaseHas("access_tokens", db.Values{"id": token.ID, "revoked_at": nil})

	client.ActingAs(&owner).Delete(tokenURL).AssertRedirect("/access-tokens")
	client.AssertDatabaseMissing("access_tokens", db.Values{"id": token.ID, "revoked_at": nil})
}

func TestTheMCPAddressComesFromAppURL(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://docs.example.com"}))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/access-tokens").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("mcpUrl", "https://docs.example.com/api/mcp").Etc()
	})
}
