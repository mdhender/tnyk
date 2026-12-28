package datastore

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/tnyc/engine"
	"app/tnyc/internal/store"
	"app/tnyc/model"
	"app/tnyc/orders"
)

// ImportGame releases setup and optionally files the legacy folder's inputs for Lune 1.
func ImportGame(ctx context.Context, dir string, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := ImportTurn(ctx, dir); err != nil {
			return err
		}
		if err := ReleaseTurn(ctx, 0); err != nil {
			return err
		}
		if userID == 0 {
			return nil
		}
		exists, err := db.SelectOne[bool](ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = ?)`, userID)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("account %d does not exist", userID)
		}
		files, err := store.ReadOrderFiles(dir)
		if err != nil {
			return err
		}
		for _, f := range files {
			if _, err := db.Exec(ctx, `
				INSERT INTO order_files(turn_no, player_id, orders, submitted_by, submitted_at)
				VALUES(1, ?, ?, ?, ?)`, f.PlayerID, f.Text, userID, date.Now(ctx)); err != nil {
				return fmt.Errorf("import p%d.txt: %w", f.PlayerID, err)
			}
		}
		designs, err := store.LoadCharacterDesigns(dir)
		if err != nil {
			return err
		}
		for _, d := range designs {
			if err := orders.ValidateCharacterDesign(d); err != nil {
				return err
			}
			id, err := db.SelectOne[int64](ctx, `
				INSERT INTO character_designs
				(turn_no, user_id, entity_id, name, armor, attitude, start_location, location_id, description, rumors)
				VALUES(1, ?, nullif(?,0), ?, ?, ?, ?, nullif(?,0), ?, ?) RETURNING id`,
				userID, d.ID, d.Name, d.Armor, d.Attitude, d.StartLocation, d.LocationID, d.Description, d.Rumors)
			if err != nil {
				return err
			}
			for skill, level := range d.Skills {
				if _, err := db.Exec(ctx, `INSERT INTO character_design_skills(design_id,skill_id,level) VALUES(?,?,?)`, id, skill, level); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

type TurnStatus struct {
	Open     *int
	Released *int
	Ran      bool
	Stale    bool
}

func LoadTurnStatus(ctx context.Context) (TurnStatus, error) {
	return db.SelectOne[TurnStatus](ctx, `SELECT
		(SELECT turn_no FROM turns WHERE released_at IS NULL) AS open,
		(SELECT MAX(turn_no) FROM turns WHERE released_at IS NOT NULL) AS released,
		EXISTS(SELECT 1 FROM turns WHERE released_at IS NULL AND run_at IS NOT NULL) AS ran,
		EXISTS(SELECT 1 FROM turns WHERE released_at IS NULL AND stale) AS stale`)
}

// RunTurn runs inside the command's transaction so inputs and results share one snapshot.
func RunTurn(ctx context.Context, turn int) error {
	return RunTurnAs(ctx, turn, 0)
}

func RunTurnAs(ctx context.Context, turn int, userID int64) error {
	if !db.InTransaction(ctx) {
		return fmt.Errorf("running a turn requires a transaction")
	}
	started := date.Now(ctx)
	world, err := loadState(ctx, turn-1)
	if err != nil {
		return err
	}
	files, err := db.Select[store.OrderFile](ctx, `SELECT player_id,orders AS text FROM order_files WHERE turn_no = ? ORDER BY player_id`, turn)
	if err != nil {
		return err
	}
	parsed, err := store.ParseOrderFiles(files)
	if err != nil {
		return err
	}

	var designs []orders.CharacterDesign
	var lastID int64
	for r, err := range db.Cursor[struct {
		orders.CharacterDesign
		DesignID int64
		SkillID  *model.SkillID
		Level    *int
	}](ctx, `
		SELECT d.id AS design_id, coalesce(d.entity_id,0) AS id, d.name, d.armor, d.attitude,
		       d.start_location, coalesce(d.location_id,0) AS location_id, d.description, d.rumors,
		       s.skill_id, s.level
		FROM character_designs d LEFT JOIN character_design_skills s ON s.design_id = d.id
		WHERE d.turn_no = ? ORDER BY d.id`, turn) {
		if err != nil {
			return err
		}
		if len(designs) == 0 || r.DesignID != lastID {
			r.Skills = make(map[model.SkillID]int)
			designs = append(designs, r.CharacterDesign)
			lastID = r.DesignID
		}
		if r.SkillID != nil {
			designs[len(designs)-1].Skills[*r.SkillID] = *r.Level
		}
	}

	corrections, err := activeCorrections(ctx, turn)
	if err != nil {
		return err
	}
	var applications []application
	result, err := engine.RunTurnFacts(world, designs, parsed, func(s *model.State) error {
		var err error
		applications, err = replay(ctx, s, corrections)
		return err
	})
	if err != nil {
		return fmt.Errorf("run turn %d: %w", turn, err)
	}
	if err := retireRun(ctx, turn, userID); err != nil {
		return err
	}
	if err := saveTurn(ctx, turn, result.State, applications); err != nil {
		return err
	}
	for player, report := range result.Reports {
		if err := saveReport(ctx, turn, report); err != nil {
			return fmt.Errorf("save turn %d report for player %d: %w", turn, player, err)
		}
	}
	// Character names are unique and the engine assigns the final entity IDs.
	if _, err := db.Exec(ctx, `
		INSERT INTO player_accounts(player_id, turn_no, user_id)
		SELECT e.entity_id, d.turn_no, d.user_id FROM character_designs d
		JOIN entity_states e ON e.turn_no = d.turn_no AND e.name = d.name
		WHERE d.turn_no = ?`, turn); err != nil {
		return err
	}
	for seq, line := range result.EngineLines {
		if _, err := db.Exec(ctx, `INSERT INTO engine_log_lines(turn_no,seq,text) VALUES(?,?,?)`, turn, seq, line); err != nil {
			return err
		}
	}
	run, err := db.SelectOne[int64](ctx, `INSERT INTO turn_runs(turn_no,started_by,started_at,completed_at)
		VALUES (?,nullif(?,0),?,?) RETURNING id`, turn, userID, started, date.Now(ctx))
	if err != nil {
		return err
	}
	for _, a := range applications {
		if err := a.save(ctx, turn, run); err != nil {
			return err
		}
	}
	_, err = db.Exec(ctx, `UPDATE turns SET current_run_id=?, stale=0 WHERE turn_no=?`, run, turn)
	return err
}

func retireRun(ctx context.Context, turn int, userID int64) error {
	_, err := db.Exec(ctx, `UPDATE turn_runs SET discarded_at=?, discarded_by=nullif(?,0)
		WHERE id=(SELECT current_run_id FROM turns WHERE turn_no=? AND released_at IS NULL)`, date.Now(ctx), userID, turn)
	return err
}

func DiscardTurn(ctx context.Context, turn int) error {
	return DiscardTurnAs(ctx, turn, 0)
}

func DiscardTurnAs(ctx context.Context, turn int, userID int64) error {
	if !db.InTransaction(ctx) {
		return fmt.Errorf("discarding a turn requires a transaction")
	}
	if err := retireRun(ctx, turn, userID); err != nil {
		return err
	}
	if err := finishRun(ctx, turn, `UPDATE turns SET run_at = NULL, current_run_id=NULL, stale=0`); err != nil {
		return err
	}
	return clearResults(ctx, turn)
}

func ReleaseTurn(ctx context.Context, turn int) error {
	if !db.InTransaction(ctx) {
		return fmt.Errorf("releasing a turn requires a transaction")
	}
	stale, err := db.SelectOne[bool](ctx, `SELECT EXISTS(SELECT 1 FROM turns WHERE turn_no=? AND stale)`, turn)
	if err != nil {
		return err
	}
	if stale {
		return fmt.Errorf("turn %d inputs changed; rerun before release", turn)
	}
	if err := finishRun(ctx, turn, `UPDATE turns SET released_at = ?`, date.Now(ctx)); err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT INTO turns(turn_no) VALUES(?)`, turn+1)
	return err
}

func finishRun(ctx context.Context, turn int, update string, args ...any) error {
	result, err := db.Exec(ctx, update+` WHERE turn_no = ? AND run_at IS NOT NULL AND released_at IS NULL`, append(args, turn)...)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("turn %d has no open results; run turn:run first", turn)
	}
	return nil
}
