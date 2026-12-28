package engine

import (
	"fmt"
	"slices"

	"app/tnyc/model"
)

func (r *Runner) startExplore(e *model.Entity) (int, bool) {
	if e.Kind == model.KindThing || e.Kind == model.KindPlace {
		r.reports.LogEntity(e.ID, "Day %d: EXPLORE failed: %s cannot explore", r.clock, e.Kind)
		return 0, false
	}
	return model.DaysPerWeek, true
}

func (r *Runner) completeExplore(e *model.Entity) {
	e.MarkVisited(e.Location)
	r.reports.LogEntity(e.ID, "Day %d: Explored current location", r.clock)
	r.observePlace(e, true)
}

func (r *Runner) observePlace(observer *model.Entity, showExits bool) {
	if observer == nil || observer.Kind == model.KindPlace || observer.IsDead() {
		return
	}
	place := r.state.Entities[observer.Location]
	if place == nil || place.Place == nil {
		return
	}
	p := place.Place
	seen := &PlaceSighting{PlaceID: place.ID, Name: place.Name, Terrain: p.Terrain, Population: p.Population,
		Walls: p.Walls, Damage: p.Damage, Lord: place.Lord, Market: slices.Clone(p.Market)}
	if showExits {
		for _, ex := range p.Exits {
			x := ExitSighting{Direction: ex.Direction, Name: ex.Name, Terrain: ex.Terrain, DestID: ex.DestID, DestName: fmt.Sprintf("Place %d", ex.DestID)}
			sub := ex.Direction == model.DirIn || ex.IsSublocation || p.Terrain.IsSublocation()
			if dest := r.state.Entities[ex.DestID]; dest != nil {
				x.DestName = dest.Name
				sub = sub || dest.Place != nil && dest.Place.Terrain.IsSublocation()
			}
			if !sub {
				x.TravelDays = new(TravelDays(r.state, observer.ID, &ex))
			}
			seen.Exits = append(seen.Exits, x)
		}
	}
	for _, id := range r.state.Occupants(place.ID) {
		if id == observer.ID || !r.spots(observer.ID, id) {
			continue
		}
		e := r.state.Entities[id]
		o := OccupantSighting{EntityID: id, Name: e.Name, Kind: e.Kind, StackParent: e.StackParent,
			ColorsVisible: e.Kind != model.KindUnit || r.colorsVisible(observer.ID, e)}
		if u := e.Unit; u != nil {
			o.Count, o.Species, o.Armor = u.Count, u.Species, u.Armor
		}
		if o.ColorsVisible && e.Lord != 0 {
			o.Lord = new(e.Lord)
		}
		seen.Occupants = append(seen.Occupants, o)
	}
	r.reports.record(observer.ID, Entry{Place: seen})
}
