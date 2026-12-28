// Package devlogins signs in as any account without a password. Its route is
// registered only in the local environment.
package devlogins

import (
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := findUser(r, r.PathValue("user"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func findUser(r *web.Request, key string) (models.User, error) {
	if id, err := strconv.ParseInt(key, 10, 64); err == nil {
		return model.Find[models.User](r, id)
	}

	return model.Query[models.User]().WhereEq("email", strings.ToLower(key)).First(r)
}
