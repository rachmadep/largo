package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return auth.RedirectIntended("/dashboard")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{
		"email": user.Email,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.HasVerifiedEmail() {
		return auth.RedirectIntended("/dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Verification link sent to "+user.Email+".")
	inertia.Flash(r, "status", "We've sent a fresh verification link to your inbox.")

	return web.Back()
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		inertia.Flash(
			r,
			"status",
			"That verification link has expired or is invalid. Request a new link below.",
		)
		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Your email address is verified.")

	return auth.RedirectIntended("/dashboard")
}
