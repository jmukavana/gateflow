package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUserCanRegisterWithOrganization(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":              {"Alice"},
		"email":             {"Alice@Example.com"},
		"password":          {"password123"},
		"organization_name": {"Acme Corp"},
	}).AssertRedirect("/organizations")

	client.AssertDatabaseHas("users", db.Values{
		"email": "alice@example.com",
	})
	client.AssertDatabaseHas("organizations", db.Values{
		"name": "Acme Corp",
	})
	client.AssertDatabaseHas("organization_members", db.Values{
		"role": models.RoleOwner,
	})
}

func TestUserCanLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	hashed, err := hash.Make(client.Context(), "secret1234")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "bob@example.com"
		u.Password = hashed
	})

	client.From("/login").Post("/login", url.Values{
		"email":    {"bob@example.com"},
		"password": {"wrong-password"},
	}).AssertInvalid("email")

	client.Post("/login", url.Values{
		"email":    {"bob@example.com"},
		"password": {"secret1234"},
	}).AssertRedirect("/organizations")

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login")
}

func TestGuestsAreRedirectedFromProtectedRoutes(t *testing.T) {
	client := tests.New(t)
	client.Get("/organizations").AssertRedirect("/login")
}
