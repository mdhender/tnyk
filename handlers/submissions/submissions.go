package submissions

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
	"app/tnyc/model"
	"app/tnyc/orders"
)

type skill struct {
	ID    model.SkillID `json:"id"`
	Level int           `json:"level"`
}

type Design struct {
	DesignID      *int64         `json:"design_id"`
	Turn          int            `json:"turn"`
	Name          string         `json:"name"`
	Armor         int            `json:"armor"`
	Attitude      model.Attitude `json:"attitude"`
	StartLocation string         `json:"start_location"`
	Description   string         `json:"description"`
	Rumors        string         `json:"rumors"`
	Skills        []skill        `json:"skills"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlayGames()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID
	props := inertia.Props{"open": nil}
	err := db.Transaction(r, func(ctx context.Context) error {
		status, err := datastore.LoadTurnStatus(ctx)
		if err != nil || status.Open == nil || status.Released == nil {
			return err
		}
		turn := *status.Open
		players, err := datastore.OrderSubmissions(ctx, *status.Released, turn, user)
		if err != nil {
			return err
		}
		designs := []Design{}
		for row, err := range db.Cursor[struct {
			Design
			SkillID *model.SkillID
			Level   *int
		}](ctx, `SELECT d.id AS design_id, d.turn_no AS turn, d.name, d.armor, d.attitude,
            d.start_location, d.description, d.rumors, s.skill_id, s.level
            FROM character_designs d LEFT JOIN character_design_skills s ON s.design_id=d.id
            WHERE d.turn_no=? AND d.user_id=? ORDER BY d.id,s.skill_id`, turn, user) {
			if err != nil {
				return err
			}
			if len(designs) == 0 || *designs[len(designs)-1].DesignID != *row.DesignID {
				designs = append(designs, row.Design)
			}
			d := &designs[len(designs)-1]
			if row.SkillID != nil {
				d.Skills = append(d.Skills, skill{*row.SkillID, *row.Level})
			}
		}
		props["open"], props["players"], props["designs"], props["skills"] = turn, players, designs, model.SkillNames()
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Submissions", props)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlayGames()); err != nil {
		return web.Fail(err)
	}
	f, err := r.Bind[Design]()
	if err != nil {
		return web.Fail(err)
	}
	d := orders.CharacterDesign{Name: strings.TrimSpace(f.Name), Armor: f.Armor, Attitude: f.Attitude,
		StartLocation: strings.ToLower(f.StartLocation), Description: f.Description, Rumors: f.Rumors, Skills: map[model.SkillID]int{}}
	if d.StartLocation == "" {
		d.StartLocation = "capital"
	}
	if d.StartLocation != "capital" && d.StartLocation != "random" {
		return web.Invalid("start_location", "Choose the capital or a random location.")
	}
	if strings.ContainsAny(d.Name, "\r\n\x00") {
		return web.Invalid("name", "Use a single line for the name.")
	}
	for _, s := range f.Skills {
		if _, exists := d.Skills[s.ID]; exists {
			return web.Invalid("skills", "Choose each skill only once.")
		}
		d.Skills[s.ID] = s.Level
	}
	if err := orders.ValidateCharacterDesign(d); err != nil {
		return web.Invalid("design", err.Error())
	}
	return submit(r, f.Turn, "Character design saved.", func(ctx context.Context, user int64, released int) error {
		var id int64
		if f.DesignID != nil {
			id = *f.DesignID
			if _, err := db.SelectOne[int64](ctx, `SELECT id FROM character_designs WHERE id=? AND user_id=? AND turn_no=?`, id, user, f.Turn); err != nil {
				return err
			}
		}
		world, err := datastore.LoadState(ctx, released)
		if err != nil {
			return err
		}
		// Apply to a disposable released snapshot to check name and start without exposing hidden entities.
		if _, err := orders.ApplyCharacterDesign(world, d, nil); err != nil {
			return invalid("name", "That name or starting location is unavailable.")
		}
		for name, err := range db.Cursor[string](ctx, `SELECT name FROM character_designs WHERE turn_no=? AND id<>?`, f.Turn, id) {
			if err != nil {
				return err
			}
			if strings.EqualFold(d.Name, name) {
				return invalid("name", "That name is unavailable.")
			}
		}
		if f.DesignID == nil {
			id, err = db.SelectOne[int64](ctx, `INSERT INTO character_designs
                (turn_no,user_id,name,armor,attitude,start_location,description,rumors)
                VALUES(?,?,?,?,?,?,?,?) RETURNING id`, f.Turn, user, d.Name, d.Armor, d.Attitude, d.StartLocation, d.Description, d.Rumors)
			if err != nil {
				return err
			}
		} else {
			if _, err := db.Exec(ctx, `UPDATE character_designs SET name=?,armor=?,attitude=?,start_location=?,location_id=NULL,description=?,rumors=? WHERE id=?`, d.Name, d.Armor, d.Attitude, d.StartLocation, d.Description, d.Rumors, id); err != nil {
				return err
			}
			if _, err := db.Exec(ctx, `DELETE FROM character_design_skills WHERE design_id=?`, id); err != nil {
				return err
			}
		}
		for _, s := range f.Skills {
			if _, err := db.Exec(ctx, `INSERT INTO character_design_skills(design_id,skill_id,level) VALUES(?,?,?)`, id, s.ID, s.Level); err != nil {
				return err
			}
		}
		return nil
	})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlayGames()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("design")
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Bind[struct {
		Turn int `json:"turn"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	return submit(r, f.Turn, "Character design withdrawn.", func(ctx context.Context, user int64, released int) error {
		_, err := db.SelectOne[int64](ctx, `DELETE FROM character_designs WHERE id=? AND user_id=? AND turn_no=? RETURNING id`, id, user, f.Turn)
		return err
	})
}

func submit(r *web.Request, turn int, message string, save func(context.Context, int64, int) error) *web.Response {
	err := db.Transaction(r, func(ctx context.Context) error {
		status, err := datastore.LoadTurnStatus(ctx)
		if err != nil {
			return err
		}
		if turn <= 0 || status.Open == nil || turn != *status.Open || status.Released == nil {
			return invalid("turn", "This turn is no longer open. Reload the page.")
		}
		return save(ctx, models.CurrentUser(r).ID, *status.Released)
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", message)
	return web.RedirectRoute("submissions.index")
}

func invalid(field, message string) error {
	var fields validation.Errors
	fields.Add(field, message)
	return &web.InputError{Fields: fields}
}
