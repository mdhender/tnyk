package reports

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
	"app/tnyc/model"
)

type selection struct {
	Turn      *int            `json:"turn"`
	Character *model.EntityID `json:"character"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlayGames()); err != nil {
		return web.Fail(err)
	}
	query, err := r.Query[selection]()
	params := r.URL.Query()
	if err != nil || (params.Has("turn") && query.Turn == nil) || (params.Has("character") && query.Character == nil) {
		return web.Abort(http.StatusBadRequest)
	}
	choices, err := datastore.ReleasedReports(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(choices) == 0 && query.Turn == nil && query.Character == nil {
		return inertia.Render("Reports", inertia.Props{"choices": []datastore.ReportChoice{}})
	}
	i := slices.IndexFunc(choices, func(c datastore.ReportChoice) bool {
		return (query.Turn == nil || *query.Turn == c.TurnNo) && (query.Character == nil || *query.Character == c.PlayerID)
	})
	if i < 0 {
		return web.Abort(http.StatusNotFound)
	}
	selected := choices[i]
	report, err := datastore.LoadReport(r, selected.TurnNo, selected.PlayerID)
	if err != nil {
		return web.Fail(err)
	}
	places, err := datastore.LoadMap(r, selected.TurnNo, selected.PlayerID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports", inertia.Props{
		"choices": choices, "selected": selected, "report": report.Render(), "places": mapPlaces(places),
	})
}

type place struct {
	ID          model.EntityID `json:"id"`
	Name        string         `json:"name"`
	Terrain     string         `json:"terrain"`
	Population  int            `json:"population"`
	Sublocation bool           `json:"sublocation"`
	Turn        int            `json:"turn"`
	Exits       []exit         `json:"exits"`
}

type exit struct {
	Direction       model.DirectionID `json:"direction"`
	Name            string            `json:"name"`
	Terrain         string            `json:"terrain"`
	Destination     model.EntityID    `json:"destination"`
	DestinationName string            `json:"destinationName"`
	Days            *int              `json:"days"`
	Sublocation     bool              `json:"sublocation"`
	Turn            int               `json:"turn"`
}

func mapPlaces(known []datastore.KnownPlace) []place {
	places := make([]place, 0, len(known))
	for _, p := range known {
		exits := make([]exit, 0, len(p.Exits))
		for _, x := range p.Exits {
			exits = append(exits, exit{
				Direction: x.Direction, Name: x.Name, Terrain: x.Terrain.String(),
				Destination: x.DestID, DestinationName: x.DestName, Days: x.TravelDays,
				Sublocation: x.Terrain.IsSublocation(), Turn: x.TurnNo,
			})
		}
		places = append(places, place{
			ID: p.PlaceID, Name: p.Name, Terrain: p.Terrain.String(), Population: p.Population,
			Sublocation: p.Terrain.IsSublocation(), Turn: p.TurnNo, Exits: exits,
		})
	}
	return places
}
