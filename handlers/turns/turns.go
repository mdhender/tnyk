package turns

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
)

func Store(r *web.Request) *web.Response {
	return change(r, datastore.RunTurnAs, "Turn %d ran. Review the provisional results before release.")
}

func Destroy(r *web.Request) *web.Response {
	return change(r, datastore.DiscardTurnAs, "Discarded the results for turn %d. All inputs were kept.")
}

func Update(r *web.Request) *web.Response {
	return change(r, func(ctx context.Context, turn int, _ int64) error {
		return datastore.ReleaseTurn(ctx, turn)
	}, "Released turn %d.")
}

func change(r *web.Request, action func(context.Context, int, int64) error, message string) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}
	n, err := r.PathInt("turn")
	if err != nil || n < 1 {
		return web.Abort(http.StatusNotFound)
	}
	turn := int(n)
	err = db.Transaction(r, func(ctx context.Context) error {
		status, err := datastore.LoadTurnStatus(ctx)
		if err != nil {
			return err
		}
		if status.Open == nil || *status.Open != turn {
			return fmt.Errorf("turn %d is not open", turn)
		}
		return action(ctx, turn, models.CurrentUser(r).ID)
	})
	if err != nil {
		return web.Invalid("turn", err.Error())
	}
	inertia.Flash(r, "toast", fmt.Sprintf(message, turn))
	return web.RedirectRoute("gamemaster")
}
