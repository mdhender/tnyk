package feature_test

import (
	"os"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/tnyc/datastore"
)

func TestTurnControlsRequireGamemaster(t *testing.T) {
	client := tests.New(t)
	player := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Administrator))
	client.Post("/gamemaster/turns/1/run", nil).AssertRedirect("/login")
	client.Delete("/gamemaster/turns/1/run").AssertRedirect("/login")
	client.Post("/gamemaster/turns/1/release", nil).AssertRedirect("/login")
	for _, account := range []*models.User{&player, &admin} {
		browser := client.ActingAs(account)
		browser.Post("/gamemaster/turns/1/run", nil).AssertForbidden()
		browser.Delete("/gamemaster/turns/1/run").AssertForbidden()
		browser.Post("/gamemaster/turns/1/release", nil).AssertForbidden()
	}
}

func TestTurnControlsInspectDiscardRerunAndRelease(t *testing.T) {
	app := tests.New(t)
	ctx := app.Context()
	gm := app.Create(factories.User.State(factories.GamemasterAndPlayer))
	client := app.ActingAs(&gm)
	if err := datastore.ImportGame(ctx, "../../tnyc/datastore/testdata/turn-0000", gm.ID); err != nil {
		t.Fatal(err)
	}
	client.Get("/gamemaster").AssertInertia("Game").
		AssertProp("inputs.orders", 2).AssertProp("inputs.designs", 1).AssertProp("inputs.corrections", 0).
		AssertPropMissing("engineLog").AssertPropMissing("report")
	client.Post("/gamemaster/turns/0/run", nil).AssertNotFound()
	client.Post("/gamemaster/turns/bad/run", nil).AssertNotFound()
	client.Post("/gamemaster/turns/2/run", nil).AssertInvalid("turn")
	client.Post("/gamemaster/turns/1/release", nil).AssertInvalid("turn")
	client.Post("/gamemaster/turns/1/run", nil).AssertRedirect("/gamemaster")
	app.AssertDatabaseHas("turn_runs", db.Values{"turn_no": 1, "started_by": gm.ID})
	lines, err := db.Select[string](ctx, `SELECT text FROM engine_log_lines WHERE turn_no = 1 ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/gamemaster").AssertProp("ran", true).AssertProp("stale", false).
		AssertProp("engineLog", strings.Join(lines, "\n")).AssertPropCount("characters", 3).AssertProp("character", 101)
	want, err := os.ReadFile("../../tnyc/datastore/testdata/reports/1/p400.txt")
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/gamemaster?character=400").AssertProp("character", 400).AssertProp("report", string(want))
	client.Get("/player").AssertOK().AssertPropMissing("engineLog").AssertPropMissing("report").AssertPropMissing("inputs")

	client.Delete("/gamemaster/turns/1/run").AssertRedirect("/gamemaster")
	app.AssertDatabaseHas("turn_runs", db.Values{"turn_no": 1, "discarded_by": gm.ID})
	client.Get("/gamemaster").AssertProp("ran", false).AssertProp("inputs.orders", 2).AssertPropMissing("report")
	client.Post("/gamemaster/turns/1/run", nil).AssertRedirect("/gamemaster")
	if _, err := db.Exec(ctx, `DELETE FROM order_files WHERE turn_no = 1 AND player_id = 101`); err != nil {
		t.Fatal(err)
	}
	client.Get("/gamemaster").AssertProp("stale", true)
	client.Post("/gamemaster/turns/1/release", nil).AssertInvalid("turn")
	client.Post("/gamemaster/turns/1/run", nil).AssertRedirect("/gamemaster")
	client.Post("/gamemaster/turns/1/release", nil).AssertRedirect("/gamemaster")
	client.Post("/gamemaster/turns/1/run", nil).AssertInvalid("turn")
	client.Delete("/gamemaster/turns/1/run").AssertInvalid("turn")
	client.Post("/gamemaster/turns/1/release", nil).AssertInvalid("turn")
	client.Get("/gamemaster").AssertProp("open", 2).AssertProp("released", 1).AssertProp("ran", false).
		AssertProp("inputs.orders", 0).AssertPropMissing("report").AssertPropMissing("engineLog")
}
