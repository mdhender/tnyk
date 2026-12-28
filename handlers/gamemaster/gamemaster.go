package gamemaster

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
	"app/tnyc/model"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}
	status, err := datastore.LoadTurnStatus(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Game", inertia.Props{
		"open": status.Open, "released": status.Released, "lunesPerYear": model.LunesPerYear,
		"ran": status.Ran,
	})
}
