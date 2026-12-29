package worldmap

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
	"app/tnyc/model"
)

type place struct {
	ID          model.EntityID `json:"id"`
	Name        string         `json:"name"`
	Terrain     string         `json:"terrain"`
	Population  int            `json:"population"`
	Sublocation bool           `json:"sublocation"`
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
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}
	status, err := datastore.LoadTurnStatus(r)
	if err != nil {
		return web.Fail(err)
	}
	if status.Released == nil {
		return inertia.Render("WorldMap", inertia.Props{"turn": nil})
	}
	world, err := datastore.LoadState(r, *status.Released)
	if err != nil {
		return web.Fail(err)
	}
	places := []place{}
	for _, id := range world.SortedEntityIDs() {
		e := world.Entities[id]
		if e.Place == nil {
			continue
		}
		exits := make([]exit, 0, len(e.Place.Exits))
		for _, x := range e.Place.Exits {
			dest := ""
			d := world.Entities[x.DestID]
			if d != nil {
				dest = d.Name
			}
			// Without a fixed time, the engine derives travel days from the moving stack's speed.
			var days *int
			switch {
			case x.Direction == model.DirIn || x.IsSublocation || e.Place.Terrain.IsSublocation() ||
				(d != nil && d.Place != nil && d.Place.Terrain.IsSublocation()):
				days = new(model.DaysPerWeek)
			case x.BaseDays > 0:
				days = &x.BaseDays
			}
			exits = append(exits, exit{
				Direction: x.Direction, Name: x.Name, Terrain: x.Terrain.String(), Destination: x.DestID,
				DestinationName: dest, Days: days, Sublocation: x.Terrain.IsSublocation(),
			})
		}
		places = append(places, place{
			ID: id, Name: e.Name, Terrain: e.Place.Terrain.String(), Population: e.Place.Population,
			Sublocation: e.Place.Terrain.IsSublocation(), Exits: exits,
		})
	}
	return inertia.Render("WorldMap", inertia.Props{
		"turn": *status.Released, "capital": world.Meta.CapitalID, "places": places,
	})
}
