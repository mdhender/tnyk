package datastore

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/tnyc/engine"
	"app/tnyc/model"
)

func saveReport(ctx context.Context, turn int, r engine.Report) error {
	player := r.PlayerID
	for _, s := range r.Sections {
		if _, err := db.Exec(ctx, `
			INSERT INTO report_sections(turn_no,player_id,entity_id,name,kind,location,location_name,
				count,species,armor,silver,morale,attitude,lord,loyalty,is_player,stack_parent,garrison,active_verb,remaining_days)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, turn, player, s.EntityID, s.Name, s.Kind, s.Location, s.LocationName,
			s.Count, s.Species, s.Armor, s.Silver, s.Morale, s.Attitude, s.Lord, s.Loyalty, s.IsPlayer, s.StackParent, s.Garrison, s.ActiveVerb, s.RemainingDays); err != nil {
			return err
		}
		for _, child := range s.Children {
			if _, err := db.Exec(ctx, `INSERT INTO report_stack_children(turn_no,player_id,entity_id,child_id) VALUES(?,?,?,?)`, turn, player, s.EntityID, child); err != nil {
				return err
			}
		}
		for _, entry := range s.Entries {
			if _, err := db.Exec(ctx, `INSERT INTO report_lines(turn_no,player_id,entity_id,seq,day,text) VALUES(?,?,?,?,?,?)`,
				turn, player, s.EntityID, entry.Seq, entry.Day, entry.Text); err != nil {
				return err
			}
			if entry.Place != nil {
				if err := saveSighting(ctx, turn, player, s.EntityID, entry.Seq, entry.Place); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func saveSighting(ctx context.Context, turn int, player, observer model.EntityID, seq int, p *engine.PlaceSighting) error {
	if _, err := db.Exec(ctx, `
		INSERT INTO place_sightings(turn_no,player_id,observer_id,seq,place_id,name,terrain,population,walls,damage,lord)
		VALUES(?,?,?,?,?,?,?,?,?,?,?)`, turn, player, observer, seq, p.PlaceID, p.Name, p.Terrain, p.Population, p.Walls, p.Damage, p.Lord); err != nil {
		return err
	}
	for i, x := range p.Exits {
		if _, err := db.Exec(ctx, `
			INSERT INTO exit_sightings(turn_no,player_id,observer_id,seq,place_id,position,direction,name,terrain,dest_id,dest_name,travel_days)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, turn, player, observer, seq, p.PlaceID, i, x.Direction, x.Name, x.Terrain, x.DestID, x.DestName, x.TravelDays); err != nil {
			return err
		}
	}
	for i, m := range p.Market {
		if _, err := db.Exec(ctx, `
			INSERT INTO market_sightings(turn_no,player_id,observer_id,seq,position,commodity_id,name,side,price,start_day,end_day)
			VALUES(?,?,?,?,?,?,?,?,?,?,?)`, turn, player, observer, seq, i, m.CommodityID, m.Name, m.Side, m.Price, m.StartDay, m.EndDay); err != nil {
			return err
		}
	}
	for _, o := range p.Occupants {
		if _, err := db.Exec(ctx, `
			INSERT INTO occupant_sightings(turn_no,player_id,observer_id,seq,place_id,entity_id,name,kind,count,species,armor,colors_visible,lord,stack_parent)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, turn, player, observer, seq, p.PlaceID, o.EntityID, o.Name, o.Kind, o.Count, o.Species, o.Armor, o.ColorsVisible, o.Lord, o.StackParent); err != nil {
			return err
		}
	}
	return nil
}

// LoadReport reads only the requested player's facts. The caller controls access to open turns.
func LoadReport(ctx context.Context, turn int, player model.EntityID) (engine.Report, error) {
	r := engine.Report{PlayerID: player, Turn: turn, Year: (turn-1)/model.LunesPerYear + 1, Lune: (turn-1)%model.LunesPerYear + 1}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		const scope = ` WHERE turn_no = ? AND player_id = ? `
		sections, err := db.Select[engine.Section](ctx, `SELECT * FROM report_sections`+scope+`ORDER BY entity_id`, turn, player)
		if err != nil {
			return err
		}
		byID := make(map[model.EntityID]*engine.Section, len(sections))
		for i := range sections {
			byID[sections[i].EntityID] = &sections[i]
		}
		if byID[player] == nil {
			return fmt.Errorf("no report for player %d on turn %d", player, turn)
		}
		for row, err := range db.Cursor[struct{ EntityID, ChildID model.EntityID }](ctx, `SELECT * FROM report_stack_children`+scope+`ORDER BY child_id`, turn, player) {
			if err != nil {
				return err
			}
			s := byID[row.EntityID]
			s.Children = append(s.Children, row.ChildID)
		}
		places := make(map[int]*engine.PlaceSighting)
		for row, err := range db.Cursor[struct {
			Seq int
			engine.PlaceSighting
		}](ctx, `SELECT * FROM place_sightings`+scope, turn, player) {
			if err != nil {
				return err
			}
			places[row.Seq] = &row.PlaceSighting
		}
		for row, err := range db.Cursor[struct {
			Seq int
			engine.ExitSighting
		}](ctx, `SELECT * FROM exit_sightings`+scope+`ORDER BY position`, turn, player) {
			if err != nil {
				return err
			}
			p := places[row.Seq]
			p.Exits = append(p.Exits, row.ExitSighting)
		}
		for row, err := range db.Cursor[struct {
			Seq int
			model.MarketEntry
		}](ctx, `SELECT * FROM market_sightings`+scope+`ORDER BY position`, turn, player) {
			if err != nil {
				return err
			}
			p := places[row.Seq]
			p.Market = append(p.Market, row.MarketEntry)
		}
		for row, err := range db.Cursor[struct {
			Seq int
			engine.OccupantSighting
		}](ctx, `SELECT * FROM occupant_sightings`+scope+`ORDER BY entity_id`, turn, player) {
			if err != nil {
				return err
			}
			p := places[row.Seq]
			p.Occupants = append(p.Occupants, row.OccupantSighting)
		}
		for row, err := range db.Cursor[struct {
			EntityID model.EntityID
			engine.Entry
		}](ctx, `SELECT * FROM report_lines`+scope+`ORDER BY seq`, turn, player) {
			if err != nil {
				return err
			}
			s := byID[row.EntityID]
			if s == nil {
				return fmt.Errorf("missing report section for entity %d", row.EntityID)
			}
			row.Place = places[row.Seq]
			s.Entries = append(s.Entries, row.Entry)
		}
		r.Sections = sections
		return nil
	})
	return r, err
}

type KnownPlace struct {
	PlaceID                   model.EntityID
	Name                      string
	Terrain                   model.TerrainID
	Population, Walls, Damage int
	Lord                      model.EntityID
	TurnNo                    int
	ObserverID                model.EntityID
	Exits                     []KnownExit
}

type KnownExit struct {
	engine.ExitSighting
	TurnNo     int
	ObserverID model.EntityID
}

// LoadMap retains earlier exit listings when a later observation omits exits.
func LoadMap(ctx context.Context, asOf int, player model.EntityID) ([]KnownPlace, error) {
	var places []KnownPlace
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		places, err = db.Select[KnownPlace](ctx, `
			SELECT * FROM (
				SELECT *, row_number() OVER (PARTITION BY place_id ORDER BY turn_no DESC, seq DESC) AS rank
				FROM place_sightings WHERE player_id = ? AND turn_no <= ?
			) WHERE rank = 1 ORDER BY place_id`, player, asOf)
		if err != nil {
			return err
		}
		byID := make(map[model.EntityID]*KnownPlace, len(places))
		for i := range places {
			byID[places[i].PlaceID] = &places[i]
		}
		for row, err := range db.Cursor[struct {
			PlaceID model.EntityID
			KnownExit
		}](ctx, `
			SELECT * FROM (
				SELECT *, row_number() OVER (PARTITION BY place_id, direction ORDER BY turn_no DESC, seq DESC) AS rank
				FROM exit_sightings WHERE player_id = ? AND turn_no <= ?
			) WHERE rank = 1 ORDER BY place_id, position, direction`, player, asOf) {
			if err != nil {
				return err
			}
			p := byID[row.PlaceID]
			p.Exits = append(p.Exits, row.KnownExit)
		}
		return nil
	})
	return places, err
}
