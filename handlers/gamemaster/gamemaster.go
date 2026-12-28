package gamemaster

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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
	query, err := r.Query[struct {
		Character model.EntityID `json:"character"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	props, err := db.TransactionValue(r, func(ctx context.Context) (inertia.Props, error) {
		return dashboard(ctx, query.Character)
	})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Game", props)
}

func dashboard(ctx context.Context, character model.EntityID) (inertia.Props, error) {
	status, err := datastore.LoadTurnStatus(ctx)
	if err != nil {
		return nil, err
	}
	props := inertia.Props{
		"open": status.Open, "released": status.Released, "lunesPerYear": model.LunesPerYear,
		"ran": status.Ran, "stale": status.Stale,
	}
	if status.Open == nil || *status.Open == 0 {
		return props, nil
	}
	turn := *status.Open
	inputs, err := db.SelectOne[struct {
		Orders      int `json:"orders"`
		Designs     int `json:"designs"`
		Corrections int `json:"corrections"`
	}](ctx, `SELECT
		(SELECT COUNT(*) FROM order_files WHERE turn_no = ?) AS orders,
		(SELECT COUNT(*) FROM character_designs WHERE turn_no = ?) AS designs,
		(SELECT COUNT(*) FROM corrections WHERE turn_no = ? AND voided_at IS NULL) AS corrections`, turn, turn, turn)
	if err != nil {
		return nil, err
	}
	props["inputs"] = inputs
	if !status.Ran {
		return props, nil
	}
	lines, err := db.Select[string](ctx, `SELECT text FROM engine_log_lines WHERE turn_no = ? ORDER BY seq`, turn)
	if err != nil {
		return nil, err
	}
	props["engineLog"] = strings.Join(lines, "\n")
	characters, err := db.Select[struct {
		ID   model.EntityID `json:"id"`
		Name string         `json:"name"`
	}](ctx, `SELECT player_id AS id, name FROM report_sections WHERE turn_no = ? AND entity_id = player_id ORDER BY player_id`, turn)
	if err != nil {
		return nil, err
	}
	props["characters"] = characters
	if len(characters) == 0 {
		return props, nil
	}
	selected := characters[0].ID
	for _, c := range characters {
		if c.ID == character {
			selected = c.ID
			break
		}
	}
	report, err := datastore.LoadReport(ctx, turn, selected)
	if err != nil {
		return nil, err
	}
	props["character"] = selected
	props["report"] = report.Render()
	return props, nil
}
