package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGameDashboardsRequireTheirOwnRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Administrator))
	player := client.Create(factories.User)
	gm := client.Create(factories.User.State(factories.Gamemaster))

	client.Get("/player").AssertRedirect("/login")
	client.Get("/gamemaster").AssertRedirect("/login")
	client.ActingAs(&admin).Get("/player").AssertForbidden()
	client.ActingAs(&admin).Get("/gamemaster").AssertForbidden()
	client.ActingAs(&player).Get("/gamemaster").AssertForbidden()
	client.ActingAs(&gm).Get("/player").AssertForbidden()
	client.ActingAs(&player).Get("/player").AssertOK().AssertProp("open", nil).AssertProp("released", nil)
	client.ActingAs(&gm).Get("/gamemaster").AssertOK().AssertProp("open", nil)
}

func TestGameDashboardsKeepRunStatusOutOfPlayerView(t *testing.T) {
	client := tests.New(t)
	both := client.Create(factories.User.State(factories.GamemasterAndPlayer))
	if _, err := db.Exec(client.Context(), `INSERT INTO turns(turn_no, run_at, released_at)
		VALUES (0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP), (1, NULL, NULL)`); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&both).Get("/gamemaster").AssertProp("ran", false).AssertProp("released", 0)
	if _, err := db.Exec(client.Context(), `UPDATE turns SET run_at = CURRENT_TIMESTAMP WHERE turn_no = 1`); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&both).Get("/gamemaster").AssertProp("open", 1).AssertProp("ran", true)
	client.ActingAs(&both).Get("/player").AssertProp("open", 1).AssertProp("released", 0).AssertPropMissing("ran")
}
