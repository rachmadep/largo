package apitokens

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	apiToken, err := model.Query[models.APIToken]().
		WhereEq("token_hash", HashToken(token)).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	now := date.Now(r)
	if apiToken.IsExpired(now) {
		return nil, nil
	}

	_ = model.Update(r, &apiToken, db.Values{"last_used_at": now})

	user, err := model.Find[models.User](r, apiToken.UserID)
	return auth.Found(&user, err)
}

type RequireAbility struct {
	Ability string
}

func (m RequireAbility) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.BearerToken()
	if token == "" {
		return next(r)
	}

	apiToken, err := model.Query[models.APIToken]().
		WhereEq("token_hash", HashToken(token)).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusUnauthorized)
		}
		return web.Fail(err)
	}

	if apiToken.IsExpired(date.Now(r)) {
		return web.Abort(http.StatusUnauthorized)
	}

	if !apiToken.HasAbility(m.Ability) {
		return web.JSON(map[string]string{
			"message": fmt.Sprintf("Token lacks required ability: %s", m.Ability),
		}).WithStatus(http.StatusForbidden)
	}

	return next(r)
}
