package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
	"app/tnyc/datastore"
)

func TestCorrectionsReplayAfterSimulationAndKeepAudit(t *testing.T) {
	app := tests.New(t)
	ctx := app.Context()
	gm := app.Create(factories.User.State(factories.Gamemaster))
	player := app.Create(factories.User)
	const path = "/gamemaster/corrections"
	app.Get(path).AssertRedirect("/login")
	app.ActingAs(&player).Get(path).AssertForbidden()
	app.ActingAs(&player).Post(path, nil).AssertForbidden()
	app.ActingAs(&player).Delete(path + "/1").AssertForbidden()
	client := app.ActingAs(&gm)
	client.Get(path).AssertProp("turn", nil)
	if err := datastore.ImportGame(ctx, "../../tnyc/datastore/testdata/turn-0000", player.ID); err != nil {
		t.Fatal(err)
	}
	app.Command("turn:run").AssertSuccessful()
	form := url.Values{"turn": {"1"}, "entity": {"101"}, "field": {"silver"}, "operation": {"adjust"}, "value": {"500"}, "reason": {"Refund"}, "expected": {"4022"}}
	client.Post(path, form).AssertRedirect(path)
	app.Command("turn:release").AssertFailed()
	client.Get(path).AssertProp("stale", true).AssertProp("entries.0.expected", 4022)
	first, err := db.SelectOne[int64](ctx, `SELECT id FROM corrections WHERE created_by=?`, gm.ID)
	if err != nil {
		t.Fatal(err)
	}
	form.Del("expected")
	form.Set("entity", "201")
	client.Post(path, form).AssertRedirect(path)
	form.Set("entity", "101")
	form.Set("value", "-20")
	client.Post(path, form).AssertRedirect(path)
	form.Set("field", "population")
	form.Set("entity", "2")
	form.Set("operation", "update")
	form.Set("value", "3701")
	client.Post(path, form).AssertRedirect(path)
	form.Set("field", "level")
	form.Set("entity", "101")
	form.Set("slot", "13")
	form.Set("operation", "delete")
	form.Del("value")
	client.Post(path, form).AssertRedirect(path)
	form.Set("slot", "12")
	form.Set("operation", "insert")
	form.Set("value", "3")
	client.Post(path, form).AssertRedirect(path)
	app.Command("turn:run").AssertSuccessful()
	client.Get(path).
		AssertProp("entries.0.before", 4022).AssertProp("entries.0.after", 4522).
		AssertProp("entries.1.seq", 1).AssertProp("entries.2.seq", 2).
		AssertProp("entries.4.after", nil).AssertProp("entries.5.before", nil)
	app.AssertDatabaseHas("unit_states", db.Values{"turn_no": 1, "entity_id": 101, "effective_seq": 0, "silver": 4022})
	app.AssertDatabaseHas("unit_states", db.Values{"turn_no": 1, "entity_id": 101, "effective_seq": 2, "silver": 4502})
	app.AssertDatabaseHas("place_sightings", db.Values{"turn_no": 1, "player_id": 201, "place_id": 2, "population": 3701})
	report, err := datastore.LoadReport(ctx, 1, 101)
	if err != nil || !strings.Contains(report.Render(), "Silver 4502") {
		t.Fatalf("corrected report: %v %v", report, err)
	}
	world, err := datastore.LoadState(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	u := world.Entities[101].Unit
	if u.Silver != 4502 || u.Skills[13] != 0 || u.Skills[12] != 3 {
		t.Fatalf("corrected unit: %+v", u)
	}
	app.Command("turn:discard").AssertSuccessful()
	app.AssertDatabaseCount("correction_applications", 6)
	app.AssertDatabaseMissing("unit_states", db.Values{"turn_no": 1})
	app.Command("turn:run").AssertSuccessful()
	app.AssertDatabaseCount("correction_applications", 12)
	void := fmt.Sprintf("%s/%d", path, first)
	client.DeleteJSON(void, map[string]string{"reason": "Refund withdrawn"}).AssertRedirect(path)
	app.Command("turn:release").AssertFailed()
	app.Command("turn:run").AssertSuccessful()
	app.AssertDatabaseHas("unit_states", db.Values{"turn_no": 1, "entity_id": 101, "effective_seq": 1, "silver": 4002})
	app.AssertDatabaseCount("correction_applications", 17)
	app.Command("turn:release").AssertSuccessful()
	active, err := db.SelectOne[int64](ctx, `SELECT min(id) FROM corrections WHERE voided_at IS NULL`)
	if err != nil {
		t.Fatal(err)
	}
	client.DeleteJSON(fmt.Sprintf("%s/%d", path, active), map[string]string{"reason": "Late"}).AssertInvalid("reason")
	client.Post(path, form).AssertInvalid("correction")
	client.Post(path, url.Values{"turn": {"2"}, "entity": {"2"}, "field": {"population"}, "operation": {"adjust"}, "value": {"-17"}, "expected": {"3701"}, "reason": {"Emigration"}}).AssertRedirect(path)
	app.Command("turn:run").AssertSuccessful()
	app.AssertDatabaseHas("place_states", db.Values{"turn_no": 2, "entity_id": 2, "effective_seq": 1, "population": 3684})
	next, err := datastore.LoadState(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got := next.Entities[2].Place.Population; got != 3684 {
		t.Fatalf("turn 2 population = %d, want 3684", got)
	}
}

func TestInvalidCorrectionCannotReplaceOpenResults(t *testing.T) {
	app := tests.New(t)
	gm := app.Create(factories.User.State(factories.Gamemaster))
	client := app.ActingAs(&gm)
	app.Command("game:import ../../tnyc/datastore/testdata/turn-0000").AssertSuccessful()
	app.Command("turn:run").AssertSuccessful()
	const path = "/gamemaster/corrections"
	form := url.Values{"turn": {"1"}, "entity": {"101"}, "field": {"is_player"}, "operation": {"update"}, "value": {"1"}, "reason": {"Test"}}
	client.Post(path, form).AssertInvalid("correction")
	form.Set("field", "silver")
	form.Set("expected", "999999")
	client.Post(path, form).AssertRedirect(path)
	app.Command("turn:run").AssertFailed()
	app.AssertDatabaseEmpty("correction_applications")
	app.AssertDatabaseHas("turns", db.Values{"turn_no": 1, "stale": true})
	app.AssertDatabaseHas("turn_runs", db.Values{"turn_no": 1, "discarded_at": nil})
	app.Command("turn:release").AssertFailed()
}
