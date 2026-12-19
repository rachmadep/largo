package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSocialLoginCreatesPasswordlessUserAndHandlesDenial(t *testing.T) {
	client := tests.New(t)

	// Denied GitHub OAuth returns to login without creating a user.
	deniedClient := client.FakeSocialDenied(social.GitHub)
	deniedClient.Get("/auth/github/callback").
		AssertRedirect("/login")

	// Google OAuth creates a verified passwordless user and logs them in.
	googleClient := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-9988",
		Name:          "Rina Wijaya",
		Email:         "rina.social@example.com",
		EmailVerified: true,
	})
	googleClient.Get("/auth/google/callback").
		AssertRedirect("/dashboard")

	user, err := model.Query[models.User]().
		WhereEq("email", "rina.social@example.com").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.HasPassword() {
		t.Fatal("expected social user to have no password initially")
	}
	if user.EmailVerifiedAt == nil {
		t.Fatal("expected verified email from Google profile")
	}
	if user.Provider == nil || *user.Provider != social.Google {
		t.Fatalf("expected google provider, got %v", user.Provider)
	}

	// Cannot unlink social account until a password is set.
	client.ActingAs(&user).
		From("/settings").
		Delete("/settings/social").
		AssertStatus(422)

	// Set initial password without current_password.
	client.ActingAs(&user).
		From("/settings").
		Put("/settings/password", url.Values{
			"password":              {"newstrongpass1"},
			"password_confirmation": {"newstrongpass1"},
		}).
		AssertRedirect("/settings")

	refreshed := client.Find[models.User](user.ID)
	if !refreshed.HasPassword() {
		t.Fatal("expected password to be set")
	}

	// Now unlink succeeds.
	client.ActingAs(&refreshed).
		From("/settings").
		Delete("/settings/social").
		AssertRedirect("/settings")

	afterUnlink := client.Find[models.User](user.ID)
	if afterUnlink.Provider != nil {
		t.Fatalf("expected provider to be nil after unlink, got %v", *afterUnlink.Provider)
	}
}

func TestActiveSessionsManagerCanRevokeOtherSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	now := date.Now(client.Context())

	if err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id":            "other-session-1",
		"user_id":       user.ID,
		"ip_address":    "203.0.113.10",
		"user_agent":    "Mozilla/5.0 Chrome/130.0",
		"payload":       "e30=",
		"last_activity": now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id":            "other-session-2",
		"user_id":       user.ID,
		"ip_address":    "203.0.113.11",
		"user_agent":    "Mozilla/5.0 Firefox/132.0",
		"payload":       "e30=",
		"last_activity": now,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Get("/settings").
		AssertOK().
		AssertInertia("Settings/Index")

	client.ActingAs(&user).
		From("/settings").
		Delete("/settings/sessions/other-session-1").
		AssertRedirect("/settings")

	client.AssertDatabaseMissing("sessions", db.Values{"id": "other-session-1"})
	client.AssertDatabaseHas("sessions", db.Values{"id": "other-session-2"})

	client.ActingAs(&user).
		From("/settings").
		Post("/settings/sessions/logout-others", nil).
		AssertRedirect("/settings")

	client.AssertDatabaseMissing("sessions", db.Values{"id": "other-session-2"})
}
