package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("workspace.{user}", func(r *web.Request, user *models.User) (bool, error) {
		return strconv.FormatInt(user.ID, 10) == r.PathValue("user"), nil
	})
}
