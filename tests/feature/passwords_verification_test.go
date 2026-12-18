package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanRequestAndResetForgottenPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.Get("/forgot-password").
		AssertOK().
		AssertInertia("Auth/ForgotPassword")

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{
			"email": {user.Email},
		}).
		AssertRedirect("/forgot-password")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 queued reset password email, got %d", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).
		AssertOK().
		AssertInertia("Auth/ResetPassword").
		AssertProp("valid", true).
		AssertProp("email", user.Email)

	client.From(link.RequestURI()).
		Post("/reset-password", url.Values{
			"token":                 {token},
			"email":                 {user.Email},
			"password":              {"new-strong-password"},
			"password_confirmation": {"new-strong-password"},
		}).
		AssertRedirect("/login")

	client.From("/login").
		Post("/login", url.Values{
			"email":    {user.Email},
			"password": {"new-strong-password"},
		}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestUsersCanVerifyAndReverifyEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		Get("/email/verify").
		AssertOK().
		AssertInertia("Auth/VerifyEmail").
		AssertProp("email", user.Email)

	client.ActingAs(&user).
		From("/email/verify").
		Post("/email/verification-notification", nil).
		AssertRedirect("/email/verify")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 verification email, got %d", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Get(link.RequestURI()).
		AssertRedirect("/dashboard")

	reloaded, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.HasVerifiedEmail() {
		t.Fatal("expected user email_verified_at to be populated after verification")
	}
}

func TestChangingProfileEmailClearsVerificationAndQueuesNewLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/settings").
		Patch("/settings/profile", url.Values{
			"name":  {user.Name},
			"email": {"new-address@example.com"},
		}).
		AssertRedirect("/settings")

	reloaded, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Email != "new-address@example.com" || reloaded.HasVerifiedEmail() {
		t.Fatalf("expected unverified email new-address@example.com, got %+v", reloaded)
	}

	emails.AssertQueuedTimes[auth.VerificationEmail](1)
}
