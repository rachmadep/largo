package featureflags

import (
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ToggleForm struct {
	Enabled bool `json:"enabled"`
}

func (f *ToggleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled),
	)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	name := r.PathValue("feature")

	flag, ok := feature.Find(r, name)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[ToggleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := feature.For(user).Set(r, flag, form.Enabled); err != nil {
		return web.Fail(err)
	}

	if form.Enabled {
		inertia.Flash(r, "toast", "Feature enabled.")
	} else {
		inertia.Flash(r, "toast", "Feature disabled.")
	}

	return web.Back()
}
