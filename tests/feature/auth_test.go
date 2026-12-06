package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/users").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertProp("user", nil).AssertPropMissing("tags")
}

func TestThereIsNoRegistration(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertNotFound()
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"nope"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"nope"}}
	for range 5 {
		client.From("/login").Post("/login", wrong)
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts. Please try again later.").
		AssertGuest()
}
