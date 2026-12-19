package activesessions

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sessionID := r.PathValue("session")
	currentID := r.Session().ID()

	if sessionID == "" {
		return web.Abort(http.StatusNotFound)
	}
	if sessionID == currentID {
		inertia.Flash(r, "toast", "You cannot revoke your current active session. Use Sign out instead.")
		return web.Back()
	}

	deleted, err := db.Table("sessions").
		WhereEq("id", sessionID).
		WhereEq("user_id", user.ID).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Abort(http.StatusNotFound)
	}

	inertia.Flash(r, "toast", "Session revoked.")
	return web.Back()
}

func DestroyOthers(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	currentID := r.Session().ID()

	if _, err := db.Table("sessions").
		WhereEq("user_id", user.ID).
		Where("id", "!=", currentID).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Logged out all other browser sessions.")
	return web.Back()
}
