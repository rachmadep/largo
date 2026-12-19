package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLoginFromDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/settings").AssertRedirect("/login")
}

func TestUsersCanRegisterAndAreLoggedIn(t *testing.T) {
	client := tests.New(t)

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {"Ayu Lestari"},
			"email":                 {"Ayu@Example.COM"},
			"password":              {"secret123"},
			"password_confirmation": {"secret123"},
		}).
		AssertRedirect("/dashboard").
		AssertInertia("Dashboard/Index").
		AssertProp("auth.user.email", "ayu@example.com").
		AssertPropMissing("auth.user.password")

	client.AssertDatabaseHas("users", db.Values{
		"name":  "Ayu Lestari",
		"email": "ayu@example.com",
	})

	created, err := model.Query[models.User]().WhereEq("email", "ayu@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if created.Password == nil || *created.Password == "secret123" || *created.Password == "" {
		t.Fatalf("expected hashed password, got %v", created.Password)
	}

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard/Index")
}

func TestRegistrationRejectsDuplicateEmailAndShortPassword(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {"Other"},
			"email":                 {existing.Email},
			"password":              {"short"},
			"password_confirmation": {"mismatch"},
		}).
		AssertRedirectBackWithErrors("email", "password")
}

func TestUsersCanLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"password"},
		}).
		AssertRedirect("/dashboard").
		AssertInertia("Dashboard/Index").
		AssertProp("auth.user.email", user.Email)

	// Authenticated users visiting guest pages redirect to dashboard.
	client.Get("/login").AssertRedirect("/dashboard")
	client.Get("/register").AssertRedirect("/dashboard")

	// Logout clears session and protects dashboard again.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestLoginFailsWithInvalidPasswordAndThrottlesAfterFiveAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/login").
			Post("/login", url.Values{
				"email":    {user.Email},
				"password": {"wrong-password"},
			}).
			AssertRedirectBackWithErrors("email")
	}

	// Sixth attempt within the minute is throttled even with the right password.
	client.From("/login").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"password"},
		}).
		AssertRedirectBackWithErrors("email")
}
