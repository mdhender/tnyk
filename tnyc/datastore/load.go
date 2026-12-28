package datastore

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/tnyc/internal/store"
	"app/tnyc/model"
)

// LoadState reads a consistent snapshot, including the results of asOf.
func LoadState(ctx context.Context, asOf int) (*model.State, error) {
	var s *model.State
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		s, err = loadState(ctx, asOf)
		return err
	})
	return s, err
}

// Filter tombstones only after selecting the latest row for each logical key.
func latest(table string, keys ...string) string {
	match := ""
	for _, key := range keys {
		match += " AND h." + key + " = s." + key
	}
	switch table {
	case "unit_states", "place_states", "unit_skills", "entity_attitudes":
		return ` (SELECT s.* FROM ` + table + ` s WHERE (s.turn_no, s.effective_seq) =
 (SELECT h.turn_no, h.effective_seq FROM ` + table + ` h WHERE h.turn_no <= ?` + match + `
 ORDER BY h.turn_no DESC, h.effective_seq DESC LIMIT 1)) `
	}
	return ` (SELECT s.* FROM ` + table + ` s WHERE s.turn_no =
 (SELECT MAX(h.turn_no) FROM ` + table + ` h WHERE h.turn_no <= ?` + match + `)) `
}

func loadState(ctx context.Context, turn int) (*model.State, error) {
	meta, err := db.SelectOne[model.Meta](ctx, `SELECT g.* FROM `+latest("game_settings")+` g
 JOIN turns t ON t.turn_no = ? WHERE t.run_at IS NOT NULL`, turn, turn)
	if err != nil {
		return nil, fmt.Errorf("load turn %d: %w", turn, err)
	}
	// The engine's calendar points to the next Lune to run, even in the setup folder.
	meta.Turn, meta.Year, meta.Lune = turn, turn/model.LunesPerYear+1, turn%model.LunesPerYear+1
	s := model.NewState(meta)
	for e, err := range db.Cursor[model.Entity](ctx, `SELECT a.id,a.kind,v.* FROM `+latest("entity_states", "entity_id")+` v JOIN entities a ON a.id=v.entity_id WHERE v.is_active`, turn) {
		if err != nil {
			return nil, err
		}
		s.Entities[e.ID] = &e
	}
	for r, err := range db.Cursor[struct {
		EntityID model.EntityID
		model.UnitData
	}](ctx, `SELECT *, is_dead AS dead FROM `+latest("unit_states", "entity_id"), turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.Unit = &r.UnitData
		}
	}
	for r, err := range db.Cursor[struct {
		EntityID model.EntityID
		model.PlaceData
	}](ctx, `SELECT * FROM `+latest("place_states", "entity_id"), turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.Place = &r.PlaceData
		}
	}
	for r, err := range db.Cursor[struct {
		EntityID model.EntityID
		model.ThingData
	}](ctx, `SELECT * FROM `+latest("thing_states", "entity_id"), turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.Thing = &r.ThingData
		}
	}
	for r, err := range db.Cursor[struct {
		EntityID model.EntityID
		model.VehicleData
	}](ctx, `SELECT * FROM `+latest("vehicle_states", "entity_id"), turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.Vehicle = &r.VehicleData
		}
	}
	for r, err := range db.Cursor[struct {
		EntityID model.EntityID
		model.EventData
	}](ctx, `SELECT * FROM `+latest("event_states", "entity_id"), turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.Event = &r.EventData
		}
	}
	for r, err := range db.Cursor[struct {
		PlaceID model.EntityID
		model.Exit
	}](ctx, `SELECT * FROM `+latest("place_exits", "place_id", "direction")+` WHERE is_active ORDER BY place_id,position`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.PlaceID]; e != nil && e.Place != nil {
			e.Place.Exits = append(e.Place.Exits, r.Exit)
		}
	}
	for r, err := range db.Cursor[struct {
		PlaceID model.EntityID
		model.MarketEntry
	}](ctx, `SELECT * FROM `+latest("market_entries", "place_id", "position")+` WHERE is_active ORDER BY place_id,position`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.PlaceID]; e != nil && e.Place != nil {
			e.Place.Market = append(e.Place.Market, r.MarketEntry)
		}
	}
	for r, err := range db.Cursor[struct {
		EntityID model.EntityID
		SkillID  model.SkillID
		Level    int
	}](ctx, `SELECT * FROM `+latest("unit_skills", "entity_id", "skill_id")+` WHERE level <> 0`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil && e.Unit != nil {
			if e.Unit.Skills == nil {
				e.Unit.Skills = make(map[model.SkillID]int)
			}
			e.Unit.Skills[r.SkillID] = r.Level
		}
	}
	for r, err := range db.Cursor[struct {
		EntityID, TargetID model.EntityID
		Attitude           model.Attitude
	}](ctx, `SELECT * FROM `+latest("entity_attitudes", "entity_id", "target_id")+` WHERE attitude <> 0`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.SetAttitude(r.TargetID, r.Attitude)
		}
	}
	for r, err := range db.Cursor[struct{ EntityID, PlaceID model.EntityID }](ctx, `SELECT entity_id,place_id FROM visited_places WHERE turn_no <= ?`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.MarkVisited(r.PlaceID)
		}
	}
	for r, err := range db.Cursor[orderRow](ctx, `SELECT * FROM `+latest("order_queue", "entity_id", "position")+` WHERE command IS NOT NULL ORDER BY entity_id,position`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.PendingOrders = append(e.PendingOrders, r.order())
		}
	}
	for r, err := range db.Cursor[orderRow](ctx, `SELECT * FROM `+latest("active_orders", "entity_id")+` WHERE command IS NOT NULL`, turn) {
		if err != nil {
			return nil, err
		}
		if e := s.Entities[r.EntityID]; e != nil {
			e.ActiveOrder = &model.ActiveOrder{Order: r.order(), RemainingDays: r.RemainingDays, TotalDays: r.TotalDays, StartedTurn: r.StartedTurn, StartedDay: r.StartedDay}
		}
	}
	if err := store.ValidateState(s); err != nil {
		return nil, fmt.Errorf("load turn %d: %w", turn, err)
	}
	return s, nil
}

type orderRow struct {
	EntityID                                          model.EntityID
	Command                                           model.CommandID
	Verb, Raw                                         string
	P0, P1, P2, P3                                    int
	RemainingDays, TotalDays, StartedTurn, StartedDay int
}

func (r orderRow) order() model.Order {
	return model.Order{Command: r.Command, Verb: r.Verb, Params: [4]int{r.P0, r.P1, r.P2, r.P3}, Raw: r.Raw}
}
