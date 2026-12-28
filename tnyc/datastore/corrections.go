package datastore

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/tnyc/model"
)

// A form selects a ruling, never a SQL table or a column name.
type Correction struct {
	ID        int64          `json:"-"`
	Field     string         `json:"field"`
	Entity    model.EntityID `json:"entity"`
	Slot      int            `json:"slot"`
	Operation string         `json:"operation"`
	Value     *int           `json:"value"`
	Expected  *int           `json:"expected"`
	Reason    string         `json:"reason"`
}

type correctionRule struct {
	table, slot string
	min, max    int
}

var rules = map[string]correctionRule{
	"silver":     {"unit_states", "", 0, math.MaxInt},
	"population": {"place_states", "", 0, math.MaxInt},
	"level":      {"unit_skills", "skill_id", 1, 10},
	"attitude":   {"entity_attitudes", "target_id", 1, 3},
}

func (c Correction) validate(s *model.State) error {
	rule, ok := rules[c.Field]
	if !ok {
		return fmt.Errorf("choose a supported correction")
	}
	e := s.Entities[c.Entity]
	if e == nil {
		return fmt.Errorf("invalid %s target %d", c.Field, c.Entity)
	}
	if rule.slot == "" && c.Slot != 0 {
		return fmt.Errorf("unexpected secondary key for %s", c.Field)
	}
	switch c.Field {
	case "silver", "level":
		if e.Unit == nil {
			return fmt.Errorf("entity %d is not a unit", c.Entity)
		}
		if c.Field == "level" && !model.SkillID(c.Slot).IsValid() {
			return fmt.Errorf("unknown skill %d", c.Slot)
		}
	case "population":
		if e.Place == nil {
			return fmt.Errorf("entity %d is not a place", c.Entity)
		}
	case "attitude":
		if c.Slot <= 0 || s.Entities[model.EntityID(c.Slot)] == nil {
			return fmt.Errorf("unknown attitude target %d", c.Slot)
		}
	}
	switch c.Operation {
	case "insert", "delete":
		if rule.slot == "" || c.Operation == "insert" && c.Expected != nil {
			return fmt.Errorf("invalid %s for %s", c.Operation, c.Field)
		}
	case "adjust":
		if c.Field == "attitude" {
			return fmt.Errorf("attitudes cannot be adjusted")
		}
	case "update":
	default:
		return fmt.Errorf("unsupported operation")
	}
	if (c.Operation == "delete") != (c.Value == nil) {
		return fmt.Errorf("supply a value except when deleting")
	}
	if c.Value != nil && c.Operation != "adjust" && (*c.Value < rule.min || *c.Value > rule.max) {
		return fmt.Errorf("%s must be between %d and %d", c.Field, rule.min, rule.max)
	}
	if c.Expected != nil && (*c.Expected < rule.min || *c.Expected > rule.max) {
		return fmt.Errorf("invalid expected %s", c.Field)
	}
	return nil
}

func RecordCorrection(ctx context.Context, turn int, user int64, c Correction) error {
	if turn < 1 || strings.TrimSpace(c.Reason) == "" {
		return fmt.Errorf("an open turn and a reason are required")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Only released identities are stable across discards and reruns.
		s, err := loadState(ctx, turn-1)
		if err != nil {
			return err
		}
		if err := c.validate(s); err != nil {
			return err
		}
		rule := rules[c.Field]
		keys := map[string]int{"entity_id": int(c.Entity)}
		if rule.slot != "" {
			keys[rule.slot] = c.Slot
		}
		encoded, err := json.Marshal(keys)
		if err != nil {
			return err
		}
		res, err := db.Exec(ctx, `INSERT INTO corrections(turn_no,operation,table_name,keys,data,expected,reason,created_by,created_at)
   SELECT turn_no,?,?,?,CASE WHEN ? IS NOT NULL THEN json_object(?,?) END,
   CASE WHEN ? IS NOT NULL THEN json_object(?,?) END,?,?,? FROM turns WHERE turn_no=? AND released_at IS NULL`,
			c.Operation, rule.table, string(encoded), c.Value, c.Field, c.Value, c.Expected, c.Field, c.Expected, c.Reason, user, date.Now(ctx), turn)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n != 1 {
			return fmt.Errorf("turn %d is no longer open", turn)
		}
		return nil
	})
}

func VoidCorrection(ctx context.Context, id, user int64, reason string) error {
	if strings.TrimSpace(reason) == "" {
		return fmt.Errorf("give a reason for voiding the correction")
	}
	res, err := db.Exec(ctx, `UPDATE corrections SET voided_at=?,voided_by=?,void_reason=?
 WHERE id=? AND voided_at IS NULL AND turn_no=(SELECT turn_no FROM turns WHERE released_at IS NULL)`, date.Now(ctx), user, reason, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return fmt.Errorf("correction is no longer active on the open turn")
	}
	return nil
}

func activeCorrections(ctx context.Context, turn int) ([]Correction, error) {
	rows, err := db.Select[struct {
		ID                         int64
		Operation, TableName, Keys string
		Data, Expected             *string
	}](ctx, `SELECT id,operation,table_name,keys,data,expected FROM corrections WHERE turn_no=? AND voided_at IS NULL ORDER BY id`, turn)
	if err != nil {
		return nil, err
	}
	var result []Correction
	for _, r := range rows {
		c := Correction{ID: r.ID, Operation: r.Operation}
		for field, rule := range rules {
			if rule.table == r.TableName {
				c.Field = field
				break
			}
		}
		rule := rules[c.Field]
		var keys map[string]int
		if err := json.Unmarshal([]byte(r.Keys), &keys); err != nil {
			return nil, fmt.Errorf("correction %d: %w", r.ID, err)
		}
		c.Entity = model.EntityID(keys["entity_id"])
		delete(keys, "entity_id")
		if rule.slot != "" {
			c.Slot = keys[rule.slot]
			delete(keys, rule.slot)
		}
		if len(keys) != 0 {
			return nil, fmt.Errorf("correction %d: unexpected key", r.ID)
		}
		for _, pair := range []struct {
			raw  *string
			dest **int
		}{{r.Data, &c.Value}, {r.Expected, &c.Expected}} {
			if pair.raw == nil {
				continue
			}
			var values map[string]*int
			if err := json.Unmarshal([]byte(*pair.raw), &values); err != nil || len(values) != 1 || values[c.Field] == nil {
				return nil, fmt.Errorf("correction %d: invalid %s payload", r.ID, c.Field)
			}
			*pair.dest = values[c.Field]
		}
		result = append(result, c)
	}
	return result, nil
}

type application struct {
	id            int64
	entity        model.EntityID
	key           rowKey
	seq           int
	applied       time.Time
	before, after db.Values
}

func replay(ctx context.Context, s *model.State, corrections []Correction) ([]application, error) {
	type record struct {
		entity model.EntityID
		key    rowKey
	}
	sequences := make(map[record]int)
	var results []application
	for _, c := range corrections {
		a, err := c.apply(s)
		if err != nil {
			return nil, fmt.Errorf("correction %d: %w", c.ID, err)
		}
		k := record{a.entity, a.key}
		sequences[k]++
		a.seq = sequences[k]
		a.applied = date.Now(ctx)
		results = append(results, a)
	}
	return results, nil
}

func (c Correction) apply(s *model.State) (application, error) {
	if err := c.validate(s); err != nil {
		return application{}, err
	}
	rule := rules[c.Field]
	e := s.Entities[c.Entity]
	a := application{id: c.ID, entity: e.ID, key: rowKey{rule.table, c.Slot}}
	a.before = rowsFor(e)[a.key]
	if (a.before == nil) != (c.Operation == "insert") {
		return a, fmt.Errorf("%s conflicts with the current %s record for %d", c.Operation, c.Field, e.ID)
	}
	var current int
	switch c.Field {
	case "silver":
		current = e.Unit.Silver
	case "population":
		current = e.Place.Population
	case "level":
		current = e.Unit.Skills[model.SkillID(c.Slot)]
	case "attitude":
		current = int(e.Attitudes[model.EntityID(c.Slot)])
	}
	if c.Expected != nil && current != *c.Expected {
		return a, fmt.Errorf("expected %s %d, found %d", c.Field, *c.Expected, current)
	}
	value := 0
	if c.Value != nil {
		value = *c.Value
	}
	if c.Operation == "adjust" {
		if value > 0 && current > math.MaxInt-value || value < 0 && current < math.MinInt-value {
			return a, fmt.Errorf("%s overflow", c.Field)
		}
		value += current
		if value < rule.min || value > rule.max {
			return a, fmt.Errorf("adjusted %s is out of range", c.Field)
		}
	}
	switch c.Field {
	case "silver":
		e.Unit.Silver = value
	case "population":
		e.Place.Population = value
	case "level":
		if value == 0 {
			delete(e.Unit.Skills, model.SkillID(c.Slot))
		} else {
			if e.Unit.Skills == nil {
				e.Unit.Skills = make(map[model.SkillID]int)
			}
			e.Unit.Skills[model.SkillID(c.Slot)] = value
		}
	case "attitude":
		if value == 0 {
			delete(e.Attitudes, model.EntityID(c.Slot))
		} else {
			e.SetAttitude(model.EntityID(c.Slot), model.Attitude(value))
		}
	}
	a.after = rowsFor(e)[a.key]
	return a, nil
}

func (a application) save(ctx context.Context, turn int, run int64) error {
	row := maps.Clone(a.after)
	if row == nil {
		row = maps.Clone(a.before)
		if a.key.table == "unit_skills" {
			row["level"] = 0
		} else {
			row["attitude"] = 0
		}
	}
	row["turn_no"], row["effective_seq"] = turn, a.seq
	if err := db.Table(a.key.table).Insert(ctx, row); err != nil {
		return err
	}
	before, err := json.Marshal(a.before)
	if err != nil {
		return err
	}
	after, err := json.Marshal(a.after)
	if err != nil {
		return err
	}
	var old, next any
	if a.before != nil {
		old = string(before)
	}
	if a.after != nil {
		next = string(after)
	}
	_, err = db.Exec(ctx, `INSERT INTO correction_applications(run_id,correction_id,effective_seq,applied_at,before_data,after_data) VALUES(?,?,?,?,?,?)`, run, a.id, a.seq, a.applied, old, next)
	return err
}
