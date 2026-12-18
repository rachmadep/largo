package apitokens

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreTokenForm struct {
	Name          string   `json:"name"`
	Abilities     []string `json:"abilities"`
	ExpiresInDays int      `json:"expires_in_days"`
}

func (f *StoreTokenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Abilities, rule.Required, rule.Min(1), rule.Each(rule.In(models.APITokenAbilities...))),
		rule.Field(&f.ExpiresInDays, rule.In(0, 7, 30, 90, 365)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTokenForm]()
	if err != nil {
		return web.Fail(err)
	}

	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	plainToken := "lrg_" + hex.EncodeToString(raw)

	abilitiesJSON, err := json.Marshal(form.Abilities)
	if err != nil {
		return web.Fail(err)
	}

	var expiresAt *time.Time
	if form.ExpiresInDays > 0 {
		exp := date.Now(r).Add(time.Duration(form.ExpiresInDays) * 24 * time.Hour)
		expiresAt = &exp
	}

	user := models.CurrentUser(r)
	token := models.APIToken{
		UserID:      user.ID,
		Name:        form.Name,
		TokenHash:   HashToken(plainToken),
		TokenPrefix: plainToken[:12],
		Abilities:   string(abilitiesJSON),
		ExpiresAt:   expiresAt,
	}
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "created_token", plainToken)
	inertia.Flash(r, "toast", fmt.Sprintf("API token %q created. Copy it now—you won't see it again.", token.Name))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.FromRoute[models.APIToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteAPIToken(&token)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Revoked token %q.", token.Name))

	return web.Back()
}
