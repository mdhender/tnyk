// Package datastore persists T'Nyc turn results as changes to the preceding world.
package datastore

import (
	"context"
	"fmt"
	"maps"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/tnyc/internal/store"
	"app/tnyc/model"
)

// ImportTurn uses a legacy turn folder as the starting world of a new game.
func ImportTurn(ctx context.Context, dir string) error {
	s, err := store.LoadTurn(dir)
	if err != nil {
		return err
	}
	s.Meta.Turn, s.Meta.Year, s.Meta.Lune = 0, 1, 1
	return db.Transaction(ctx, func(ctx context.Context) error {
		result, err := db.Exec(ctx, `INSERT INTO turns(turn_no) VALUES (0) ON CONFLICT DO NOTHING`)
		if err != nil {
			return fmt.Errorf("initialize game: %w", err)
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("a game is already initialized")
		}
		return SaveTurn(ctx, 0, s)
	})
}

// SaveTurn replaces only the open turn's results. Orders and designs survive reruns.
func SaveTurn(ctx context.Context, turn int, s *model.State) error {
	return saveTurn(ctx, turn, s, nil)
}

func saveTurn(ctx context.Context, turn int, s *model.State, applications []application) error {
	if err := store.ValidateState(s); err != nil {
		return fmt.Errorf("turn %d: %w", turn, err)
	}
	if turn < 0 || s.Meta.Turn != turn || s.Meta.Year != turn/model.LunesPerYear+1 || s.Meta.Lune != turn%model.LunesPerYear+1 {
		return fmt.Errorf("state calendar does not match turn %d", turn)
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `INSERT INTO turns(turn_no) VALUES (?) ON CONFLICT(turn_no) DO NOTHING`, turn); err != nil {
			return err
		}
		status, err := db.SelectOne[struct{ Released, Ran bool }](ctx, `
			SELECT released_at IS NOT NULL AS released, run_at IS NOT NULL AS ran
			FROM turns WHERE turn_no = ?`, turn)
		if err != nil {
			return err
		}
		if status.Released {
			return fmt.Errorf("turn %d is released", turn)
		}

		prev := model.NewState(model.Meta{})
		if turn > 0 {
			prev, err = loadState(ctx, turn-1)
			if err != nil {
				return fmt.Errorf("previous turn: %w", err)
			}
		}
		if status.Ran {
			if err := clearResults(ctx, turn); err != nil {
				return err
			}
		}

		if turn == 0 || s.Meta.RNGSeed != prev.Meta.RNGSeed || s.Meta.CapitalID != prev.Meta.CapitalID || s.Meta.NextEntityID != prev.Meta.NextEntityID {
			if _, err := db.Exec(ctx, `INSERT INTO game_settings(turn_no,rng_seed,capital_id,next_entity_id) VALUES (?,?,?,?)`, turn, s.Meta.RNGSeed, s.Meta.CapitalID, s.Meta.NextEntityID); err != nil {
				return err
			}
		}
		for id, e := range s.Entities {
			if old := prev.Entities[id]; old != nil {
				if e.Kind != old.Kind {
					return fmt.Errorf("entity %d changed kind", id)
				}
				continue
			}
			if _, err := db.Exec(ctx, `INSERT INTO entities(id,kind,created_turn) VALUES (?,?,?)`, id, e.Kind, turn); err != nil {
				return err
			}
		}
		// Final observations use corrected state, but sequence zero belongs to the simulation.
		baseline := make(map[model.EntityID]map[rowKey]db.Values)
		for _, a := range applications {
			if a.seq == 1 {
				if baseline[a.entity] == nil {
					baseline[a.entity] = make(map[rowKey]db.Values)
				}
				baseline[a.entity][a.key] = a.before
			}
		}
		for id, e := range s.Entities {
			if err := saveEntity(ctx, turn, prev.Entities[id], e, baseline[id]); err != nil {
				return fmt.Errorf("entity %d: %w", id, err)
			}
		}
		for id, old := range prev.Entities {
			if s.Entities[id] == nil {
				row := entityState(old)
				row["is_active"], row["turn_no"] = false, turn
				if err := db.Table("entity_states").Insert(ctx, row); err != nil {
					return err
				}
			}
		}
		_, err = db.Exec(ctx, `UPDATE turns SET run_at = ? WHERE turn_no = ?`, date.Now(ctx), turn)
		return err
	})
}

func clearResults(ctx context.Context, turn int) error {
	for _, table := range []string{
		"game_settings", "entity_states", "entity_attitudes", "unit_states", "unit_skills",
		"place_states", "place_exits", "market_entries", "vehicle_states", "thing_states",
		"event_states", "visited_places", "order_queue", "active_orders", "player_accounts",
		"report_sections", "report_lines", "engine_log_lines",
	} {
		if _, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE turn_no = ?", turn); err != nil {
			return err
		}
	}
	_, err := db.Exec(ctx, `DELETE FROM entities WHERE created_turn = ?`, turn)
	return err
}

// Each key identifies one independently dated row within an entity.
type rowKey struct {
	table string
	slot  int
}

func saveEntity(ctx context.Context, turn int, old, e *model.Entity, baseline map[rowKey]db.Values) error {
	before, after := rowsFor(old), rowsFor(e)
	for k, row := range baseline {
		if row == nil {
			delete(after, k)
		} else {
			after[k] = maps.Clone(row)
		}
	}
	for k, row := range before {
		if _, ok := after[k]; ok {
			continue
		}
		switch k.table {
		case "unit_skills":
			row["level"] = 0
		case "entity_attitudes":
			row["attitude"] = 0
		case "place_exits", "market_entries":
			row["is_active"] = false
		case "order_queue", "active_orders":
			row["command"] = nil
		default:
			return fmt.Errorf("cannot remove %s row %d", k.table, k.slot)
		}
		delete(before, k)
		after[k] = row
	}
	for k, row := range after {
		if maps.Equal(before[k], row) {
			continue
		}
		row["turn_no"] = turn
		if err := db.Table(k.table).Insert(ctx, row); err != nil {
			return err
		}
	}
	return nil
}

func entityState(e *model.Entity) db.Values {
	return db.Values{
		"entity_id": e.ID, "name": e.Name, "location": e.Location, "lord": e.Lord, "loyalty": e.Loyalty,
		"default_attitude": e.DefaultAttitude, "garrison": e.Garrison, "stack_parent": e.StackParent, "is_active": true,
	}
}

func rowsFor(e *model.Entity) map[rowKey]db.Values {
	if e == nil {
		return nil
	}
	id := e.ID
	rows := map[rowKey]db.Values{{"entity_states", 0}: entityState(e)}
	for target, a := range e.Attitudes {
		if a != model.AttitudeUnset {
			rows[rowKey{"entity_attitudes", int(target)}] = db.Values{"entity_id": id, "target_id": target, "attitude": a}
		}
	}
	for place, visited := range e.VisitedPlaces {
		if visited {
			rows[rowKey{"visited_places", int(place)}] = db.Values{"entity_id": id, "place_id": place}
		}
	}
	for i, o := range e.PendingOrders {
		row := orderValues(id, o)
		row["position"] = i
		rows[rowKey{"order_queue", i}] = row
	}
	if a := e.ActiveOrder; a != nil {
		row := orderValues(id, a.Order)
		row["remaining_days"], row["total_days"] = a.RemainingDays, a.TotalDays
		row["started_turn"], row["started_day"] = a.StartedTurn, a.StartedDay
		rows[rowKey{"active_orders", 0}] = row
	}
	if u := e.Unit; u != nil {
		rows[rowKey{"unit_states", 0}] = db.Values{
			"entity_id": id, "species": u.Species, "count": u.Count, "armor": u.Armor, "silver": u.Silver, "morale": u.Morale,
			"wounds": u.Wounds, "captive_of": u.CaptiveOf, "is_player": u.IsPlayer, "is_mercenary": u.IsMercenary,
			"mercenary_salary": u.MercenarySalary, "contract_lunes": u.ContractLunes, "is_illusion": u.IsIllusion, "is_dead": u.Dead,
		}
		for skill, level := range u.Skills {
			if level != 0 {
				rows[rowKey{"unit_skills", int(skill)}] = db.Values{"entity_id": id, "skill_id": skill, "level": level}
			}
		}
	}
	if p := e.Place; p != nil {
		rows[rowKey{"place_states", 0}] = db.Values{"entity_id": id, "terrain": p.Terrain, "population": p.Population, "walls": p.Walls, "damage": p.Damage, "peasant_silver": p.PeasantSilver}
		for i, x := range p.Exits {
			rows[rowKey{"place_exits", int(x.Direction)}] = db.Values{
				"place_id": id, "direction": x.Direction, "position": i, "name": x.Name, "terrain": x.Terrain,
				"dest_id": x.DestID, "is_sublocation": x.IsSublocation, "base_days": x.BaseDays, "is_active": true,
			}
		}
		for i, m := range p.Market {
			rows[rowKey{"market_entries", i}] = db.Values{
				"place_id": id, "position": i, "commodity_id": m.CommodityID, "name": m.Name, "side": m.Side,
				"price": m.Price, "start_day": m.StartDay, "end_day": m.EndDay, "is_active": true,
			}
		}
	}
	if v := e.Vehicle; v != nil {
		rows[rowKey{"vehicle_states", 0}] = db.Values{"entity_id": id, "travel_days": v.TravelDays, "capacity": v.Capacity, "silver": v.Silver}
	}
	if t := e.Thing; t != nil {
		rows[rowKey{"thing_states", 0}] = db.Values{"entity_id": id, "commodity_id": t.CommodityID, "count": t.Count, "travel_days": t.TravelDays, "portable": t.Portable, "silver": t.Silver}
	}
	if v := e.Event; v != nil {
		rows[rowKey{"event_states", 0}] = db.Values{"entity_id": id, "event_type": v.EventType, "remaining_lunes": v.RemainingLunes, "target_id": v.TargetID}
	}
	return rows
}

func orderValues(id model.EntityID, o model.Order) db.Values {
	return db.Values{"entity_id": id, "command": o.Command, "verb": o.Verb, "p0": o.Params[0], "p1": o.Params[1], "p2": o.Params[2], "p3": o.Params[3], "raw": o.Raw}
}
