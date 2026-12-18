package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanUpdateProfileSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	otherUser := client.Create(factories.User)

	// Cannot take another user's email.
	client.ActingAs(&user).
		From("/settings").
		Patch("/settings/profile", url.Values{
			"name":  {"Updated Name"},
			"email": {otherUser.Email},
		}).
		AssertRedirectBackWithErrors("email")

	// Can keep own email or change to a new unique email.
	client.ActingAs(&user).
		From("/settings").
		Patch("/settings/profile", url.Values{
			"name":  {"New Name"},
			"email": {"NewName@Example.COM"},
		}).
		AssertRedirect("/settings")

	client.AssertDatabaseHas("users", db.Values{
		"id":    user.ID,
		"name":  "New Name",
		"email": "newname@example.com",
	})
}

func TestUsersCanUpdatePasswordWithCurrentPasswordCheck(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	// Wrong current password fails validation.
	client.ActingAs(&user).
		From("/settings").
		Put("/settings/password", url.Values{
			"current_password":      {"wrong-password"},
			"password":              {"new-secret-123"},
			"password_confirmation": {"new-secret-123"},
		}).
		AssertRedirectBackWithErrors("current_password")

	// Correct current password updates password.
	client.ActingAs(&user).
		From("/settings").
		Put("/settings/password", url.Values{
			"current_password":      {"password"},
			"password":              {"new-secret-123"},
			"password_confirmation": {"new-secret-123"},
		}).
		AssertRedirect("/settings")

	// Logout and verify the new password signs in.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.From("/login").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"new-secret-123"},
		}).
		AssertRedirect("/dashboard")
}
