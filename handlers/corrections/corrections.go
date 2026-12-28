package corrections

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
	"app/tnyc/model"
)

type target struct {
	ID         model.EntityID                    `json:"id"`
	Name       string                            `json:"name"`
	Silver     *int                              `json:"silver"`
	Population *int                              `json:"population"`
	Skills     map[model.SkillID]int             `json:"skills"`
	Attitudes  map[model.EntityID]model.Attitude `json:"attitudes"`
}

type entry struct {
	ID           int64      `json:"id"`
	TurnNo       int        `json:"turn"`
	Operation    string     `json:"operation"`
	Entity       int        `json:"entity"`
	Slot         int        `json:"slot"`
	Field        string     `json:"field"`
	Value        *int       `json:"value"`
	Expected     *int       `json:"expected"`
	Reason       string     `json:"reason"`
	Creator      string     `json:"creator"`
	CreatedAt    time.Time  `json:"created"`
	Voider       *string    `json:"voider"`
	VoidReason   *string    `json:"voidReason"`
	VoidedAt     *time.Time `json:"voided"`
	EffectiveSeq *int       `json:"seq"`
	AppliedAt    *time.Time `json:"applied"`
	BeforeValue  *int       `json:"before"`
	AfterValue   *int       `json:"after"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}
	props, err := db.TransactionValue(r, inspection)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Corrections", props)
}

func inspection(ctx context.Context) (inertia.Props, error) {
	status, err := datastore.LoadTurnStatus(ctx)
	if err != nil {
		return nil, err
	}
	if status.Open == nil || status.Released == nil {
		return inertia.Props{"turn": nil}, nil
	}
	released, err := datastore.LoadState(ctx, *status.Released)
	if err != nil {
		return nil, err
	}
	world := released
	if status.Ran {
		world, err = datastore.LoadState(ctx, *status.Open)
		if err != nil {
			return nil, err
		}
	}
	targets := []target{}
	for _, id := range released.SortedEntityIDs() {
		e := world.Entities[id]
		if e == nil {
			continue
		}
		t := target{ID: id, Name: e.Name, Attitudes: e.Attitudes}
		if e.Unit != nil {
			t.Silver = &e.Unit.Silver
			t.Skills = e.Unit.Skills
		}
		if e.Place != nil {
			t.Population = &e.Place.Population
		}
		targets = append(targets, t)
	}
	skills := model.SkillNames()
	entries, err := db.Select[entry](ctx, `WITH history AS (
 SELECT c.*, CASE table_name WHEN 'unit_states' THEN 'silver' WHEN 'unit_skills' THEN 'level'
 WHEN 'place_states' THEN 'population' WHEN 'entity_attitudes' THEN 'attitude' END AS field FROM corrections c)
 SELECT c.id,c.turn_no,c.operation,c.field,c.reason,u.name AS creator,c.created_at,v.name AS voider,c.voided_at,c.void_reason,
 json_extract(c.keys,'$.entity_id') AS entity,coalesce(json_extract(c.keys,'$.skill_id'),json_extract(c.keys,'$.target_id'),0) AS slot,
 json_extract(c.data,'$.'||c.field) AS value,json_extract(c.expected,'$.'||c.field) AS expected,
 a.effective_seq,a.applied_at,json_extract(a.before_data,'$.'||c.field) AS before_value,json_extract(a.after_data,'$.'||c.field) AS after_value
 FROM history c JOIN users u ON u.id=c.created_by LEFT JOIN users v ON v.id=c.voided_by
 JOIN turns t ON t.turn_no=c.turn_no LEFT JOIN correction_applications a ON a.correction_id=c.id AND a.run_id=t.current_run_id
 ORDER BY c.turn_no DESC,c.id`)
	if err != nil {
		return nil, err
	}
	return inertia.Props{"turn": *status.Open, "ran": status.Ran, "stale": status.Stale, "targets": targets, "skills": skills, "entries": entries}, nil
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}
	f, err := r.Bind[struct {
		Turn int `json:"turn"`
		datastore.Correction
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err := datastore.RecordCorrection(r, f.Turn, models.CurrentUser(r).ID, f.Correction); err != nil {
		return web.Invalid("correction", err.Error())
	}
	inertia.Flash(r, "toast", "Correction recorded. Run the turn to apply it.")
	return web.RedirectRoute("corrections.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageGames()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("correction")
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Bind[struct {
		Reason string `json:"reason"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err := datastore.VoidCorrection(r, id, models.CurrentUser(r).ID, f.Reason); err != nil {
		return web.Invalid("reason", err.Error())
	}
	inertia.Flash(r, "toast", "Correction voided. The next run will skip it.")
	return web.RedirectRoute("corrections.index")
}
