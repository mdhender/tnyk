package feature_test

import (
	"fmt"
	"os"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestReportsRequirePlayerRole(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.Gamemaster))
	player := client.Create(factories.User)
	client.Get("/player/reports").AssertRedirect("/login")
	client.ActingAs(&gm).Get("/player/reports").AssertForbidden()
	client.ActingAs(&player).Get("/player/reports").AssertInertia("Reports").
		AssertPropCount("choices", 0).AssertPropMissing("report").AssertPropMissing("places")
	client.ActingAs(&player).Get("/player/reports?turn=bad").AssertBadRequest()
}

func TestReportsUseReleasedTurnAndHistoricalAssignment(t *testing.T) {
	client := tests.New(t)
	player := client.Create(factories.User)
	other := client.Create(factories.User)
	client.Command(fmt.Sprintf("game:import --user=%d ../../tnyc/datastore/testdata/turn-0000", player.ID)).AssertSuccessful()
	client.Command("turn:run").AssertSuccessful()
	viewer := client.ActingAs(&player)
	viewer.Get("/player/reports").AssertPropCount("choices", 0)
	viewer.Get("/player/reports?turn=1&character=400").AssertNotFound()
	if _, err := db.Exec(client.Context(), `INSERT INTO player_accounts(player_id, turn_no, user_id)
		VALUES (201, 1, ?), (101, 1, ?)`, player.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	client.Command("turn:release").AssertSuccessful()
	client.Command("turn:run").AssertSuccessful()
	if _, err := db.Exec(client.Context(), `INSERT INTO player_accounts(player_id, turn_no, user_id)
		VALUES (400, 2, NULL), (101, 2, ?)`, player.ID); err != nil {
		t.Fatal(err)
	}
	client.Command("turn:release").AssertSuccessful()
	client.Command("turn:run").AssertSuccessful()

	viewer.Get("/player/reports").AssertOK().AssertInertia("Reports").
		AssertPropCount("choices", 4).AssertProp("selected.turn", 2).AssertProp("selected.character", 101)
	viewer.Get("/player/reports?turn=2&character=201").AssertProp("selected.name", "Lady Vex").
		AssertPropCount("places", 1).AssertProp("places.0.turn", 2).AssertPropCount("places.0.exits", 4).
		AssertProp("places.0.exits.0.turn", 1).AssertProp("places.0.exits.0.destinationName", "Golden City")
	want, err := os.ReadFile("../../tnyc/datastore/testdata/reports/1/p400.txt")
	if err != nil {
		t.Fatal(err)
	}
	viewer.Get("/player/reports?turn=1&character=400").AssertProp("report", string(want)).
		AssertPropCount("places", 1).AssertProp("places.0.turn", 1).AssertProp("places.0.name", "Golden City")
	viewer.Get("/player/reports?turn=1&character=101").AssertNotFound()
	viewer.Get("/player/reports?turn=2&character=400").AssertNotFound()
	viewer.Get("/player/reports?turn=3&character=201").AssertNotFound()
	client.ActingAs(&other).Get("/player/reports").AssertPropCount("choices", 1).AssertProp("selected.turn", 1)
	client.ActingAs(&other).Get("/player/reports?turn=2&character=101").AssertNotFound()
}
