package settings

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/features"
	"app/models"
)

type TokenItem struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"token_prefix"`
	Abilities   []string   `json:"abilities"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type UpdateProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`

	user *models.User
}

func (f *UpdateProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
	)
}

type UpdatePasswordForm struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	rawTokens, err := model.Query[models.APIToken]().
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tokens := make([]TokenItem, 0, len(rawTokens))
	for _, tok := range rawTokens {
		tokens = append(tokens, TokenItem{
			ID:          tok.ID,
			Name:        tok.Name,
			TokenPrefix: tok.TokenPrefix,
			Abilities:   tok.AbilityList(),
			LastUsedAt:  tok.LastUsedAt,
			ExpiresAt:   tok.ExpiresAt,
			CreatedAt:   tok.CreatedAt,
		})
	}

	return inertia.Render("Settings/Index", inertia.Props{
		"tokens":              tokens,
		"available_abilities": models.APITokenAbilities,
		"feature_catalog":     features.Catalog,
	})
}

func UpdateProfile(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	emailChanged := false

	form := UpdateProfileForm{user: user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":  form.Name,
		"email": form.Email,
	}
	if form.Email != user.Email {
		emailChanged = true
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		user.Email = form.Email
		user.EmailVerifiedAt = nil
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Profile updated. Please verify your new email address.")
		return web.Back()
	}

	inertia.Flash(r, "toast", "Profile updated.")

	return web.Back()
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePasswordForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Password updated.")

	return web.Back()
}
