package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestWorldMapShowsReleasedPlacesToGamemasters(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.Gamemaster))
	player := client.Create(factories.User)
	client.Get("/gamemaster/map").AssertRedirect("/login")
	client.ActingAs(&player).Get("/gamemaster/map").AssertForbidden()
	viewer := client.ActingAs(&gm)
	viewer.Get("/gamemaster/map").AssertInertia("WorldMap").AssertProp("turn", nil).AssertPropMissing("places")
	client.Command("game:import ../../tnyc/datastore/testdata/turn-0000").AssertSuccessful()
	viewer.Get("/gamemaster/map").AssertOK().AssertProp("turn", 0).AssertProp("capital", 1).
		AssertPropCount("places", 5).
		AssertProp("places.0.name", "Golden City").AssertProp("places.0.sublocation", true).
		AssertProp("places.1.sublocation", false).AssertPropCount("places.1.exits", 4).
		AssertProp("places.1.exits.0.destinationName", "Golden City").AssertProp("places.1.exits.0.sublocation", true).
		AssertProp("places.1.exits.0.days", 7).AssertProp("places.1.exits.1.days", nil).
		AssertProp("places.4.terrain", "Ocean")
}
