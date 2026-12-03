package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRegistrationCreatesAPersonalWorkspace(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Taylor Otwell"},
		"email":                 {"Taylor@Example.com"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
	}).AssertRedirectContains("/w/").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com"})
	client.AssertDatabaseCount("workspaces", 1)
	client.AssertDatabaseCount("memberships", 1)
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User, func(user *models.User) {
		user.Email = "test@example.com"
	})

	client.Post("/login", url.Values{
		"email":    {"test@example.com"},
		"password": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestGuestsAreRedirectedFromWorkspacePages(t *testing.T) {
	client := tests.New(t)

	client.Get("/w/acme/customers").AssertRedirect("/login")
}
