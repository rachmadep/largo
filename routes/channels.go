package routes

import (
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("workspace.{user}", func(r *web.Request, user *models.User) (bool, error) {
		return strconv.FormatInt(user.ID, 10) == r.PathValue("user"), nil
	})

	channel.Presence("project.{project}", func(r *web.Request, user *models.User) (*broadcast.Member, error) {
		projectID, err := strconv.ParseInt(r.PathValue("project"), 10, 64)
		if err != nil || projectID <= 0 {
			return nil, nil
		}

		allowed, err := models.CanAccessProjectID(r, projectID, user.ID)
		if err != nil || !allowed {
			return nil, err
		}

		return &broadcast.Member{
			ID: strconv.FormatInt(user.ID, 10),
			Info: map[string]any{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
			},
		}, nil
	})
}
