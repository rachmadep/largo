package sociallogin

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func parseProvider(raw string) (social.Provider, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "github":
		return social.GitHub, true
	case "google":
		return social.Google, true
	default:
		return "", false
	}
}

func providerLabel(provider social.Provider) string {
	switch provider {
	case social.GitHub:
		return "GitHub"
	case social.Google:
		return "Google"
	default:
		return string(provider)
	}
}

func Redirect(r *web.Request) *web.Response {
	provider, ok := parseProvider(r.PathValue("provider"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return social.Redirect(r, provider)
}

func Callback(r *web.Request) *web.Response {
	provider, ok := parseProvider(r.PathValue("provider"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	current := models.CurrentUser(r)
	fallback := "/login"
	if current != nil {
		fallback = "/settings"
	}

	profile, err := social.User(r, provider)
	if err != nil {
		if errors.Is(err, social.ErrDenied) {
			inertia.Flash(r, "toast", providerLabel(provider)+" sign-in was cancelled.")
			return web.Redirect(fallback)
		}
		inertia.Flash(r, "toast", "Could not complete "+providerLabel(provider)+" sign-in.")
		return web.Redirect(fallback)
	}

	existingByProvider, err := model.Query[models.User]().
		WhereEq("provider", string(provider)).
		WhereEq("provider_id", profile.ID).
		First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	foundByProvider := err == nil

	if current != nil {
		if foundByProvider && existingByProvider.ID != current.ID {
			inertia.Flash(r, "toast", "That "+providerLabel(provider)+" account is already linked to another user.")
			return web.Redirect("/settings")
		}
		if err := model.Update(r, current, db.Values{
			"provider":    string(provider),
			"provider_id": profile.ID,
		}); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Connected "+providerLabel(provider)+" account.")
		return web.Redirect("/settings")
	}

	if foundByProvider {
		if err := auth.Login(r, &existingByProvider, true); err != nil {
			return web.Fail(err)
		}
		return web.RedirectRoute("dashboard")
	}

	verifiedEmail := strings.ToLower(strings.TrimSpace(profile.VerifiedEmail()))
	if verifiedEmail != "" {
		existingByEmail, err := model.Query[models.User]().
			WhereEq("email", verifiedEmail).
			First(r)
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if err == nil {
			updates := db.Values{
				"provider":    string(provider),
				"provider_id": profile.ID,
			}
			// Clear password on an unverified local account before attaching a verified OAuth identity.
			if existingByEmail.EmailVerifiedAt == nil {
				updates["password"] = nil
				updates["email_verified_at"] = date.Now(r)
			}
			if err := model.Update(r, &existingByEmail, updates); err != nil {
				return web.Fail(err)
			}
			if err := auth.Login(r, &existingByEmail, true); err != nil {
				return web.Fail(err)
			}
			return web.RedirectRoute("dashboard")
		}
	}

	email := strings.ToLower(strings.TrimSpace(profile.Email))
	if email == "" {
		inertia.Flash(r, "toast", providerLabel(provider)+" did not provide an email address.")
		return web.Redirect("/login")
	}

	name := strings.TrimSpace(profile.Name)
	if name == "" {
		local, _, _ := strings.Cut(email, "@")
		name = local
	}

	newUser := models.User{
		Name:       name,
		Email:      email,
		Password:   nil,
		Provider:   &provider,
		ProviderID: &profile.ID,
	}
	if verifiedEmail != "" {
		now := date.Now(r)
		newUser.EmailVerifiedAt = &now
	}

	if err := model.Create(r, &newUser); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &newUser, true); err != nil {
		return web.Fail(err)
	}

	if err := actions.AutoAcceptInvitationsForUser(r, &newUser); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Signed in with "+providerLabel(provider)+".")
	return web.RedirectRoute("dashboard")
}

func Unlink(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.HasPassword() {
		inertia.Flash(r, "toast", "Set a password before disconnecting your social account.")
		return web.Back().WithStatus(http.StatusUnprocessableEntity)
	}

	if err := model.Update(r, user, db.Values{
		"provider":    nil,
		"provider_id": nil,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Disconnected social account.")
	return web.Back()
}
