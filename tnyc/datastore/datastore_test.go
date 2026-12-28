package datastore_test

import (
	"context"
	"reflect"
	"testing"

	"go.laravel.com/db"

	"app/tests"
	"app/tnyc/datastore"
	"app/tnyc/engine"
	"app/tnyc/internal/store"
	"app/tnyc/model"
)

const sample = "testdata/turn-0000"

func TestSampleHistory(t *testing.T) {
	ctx := tests.New(t).Context()
	if err := datastore.ImportTurn(ctx, sample); err != nil {
		t.Fatal(err)
	}
	world, err := store.LoadTurn(sample)
	if err != nil {
		t.Fatal(err)
	}
	designs, err := store.LoadCharacterDesigns(sample)
	if err != nil {
		t.Fatal(err)
	}
	orders, err := store.LoadOrderFiles(sample)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for turn := 1; turn <= model.LunesPerYear; turn++ {
		release(t, ctx, turn-1)
		result, err := engine.RunTurn(world, designs, orders)
		if err != nil {
			t.Fatal(err)
		}
		designs, orders = nil, nil
		world = result.State
		if err := store.SaveTurn(store.TurnDir(dir, turn), world); err != nil {
			t.Fatal(err)
		}
		if err := datastore.SaveTurn(ctx, turn, world); err != nil {
			t.Fatal(err)
		}
	}
	for turn := 0; turn <= model.LunesPerYear; turn++ {
		folder := store.TurnDir(dir, turn)
		if turn == 0 {
			folder = sample
		}
		want, err := store.LoadTurn(folder)
		if err != nil {
			t.Fatal(err)
		}
		checkState(t, ctx, want)
	}
}

func TestOpenTurnChanges(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	world, err := store.LoadTurn(sample)
	if err != nil {
		t.Fatal(err)
	}
	e := world.Entities[101]
	e.SetAttitude(201, model.AttitudeHostile)
	e.Unit.IsMercenary, e.Unit.MercenarySalary, e.Unit.ContractLunes = true, 25, 4
	e.Unit.IsIllusion, e.Unit.Wounds, e.Unit.CaptiveOf = true, 7, 201
	e.PendingOrders = []model.Order{{Command: model.CmdHold}, {Command: model.CmdWork, Verb: "WORK", Raw: "work 13 5", Params: [4]int{13, 5, 3, 7}}}
	e.ActiveOrder = &model.ActiveOrder{Order: e.PendingOrders[1], RemainingDays: 2, TotalDays: 5, StartedTurn: 1, StartedDay: 26}
	world.Entities[350] = &model.Entity{ID: 350, Kind: model.KindVehicle, Name: "Ship", Location: 1, Vehicle: &model.VehicleData{TravelDays: 3, Capacity: 20, Silver: 51}}
	if err := datastore.SaveTurn(ctx, 0, world); err != nil {
		t.Fatal(err)
	}
	checkState(t, ctx, world)
	release(t, ctx, 0)
	if err := datastore.SaveTurn(ctx, 0, world); err == nil {
		t.Fatal("replaced released setup")
	}
	world.Meta = world.Meta.AdvanceCalendar()
	delete(world.Entities, 103)
	delete(e.Unit.Skills, 13)
	e.Attitudes = nil
	e.PendingOrders = e.PendingOrders[:1]
	e.ActiveOrder = nil
	e.MarkVisited(2)
	world.Entities[1].Place.Market = nil
	world.Entities[2].Place.Exits = world.Entities[2].Place.Exits[:3]
	world.Entities[351] = &model.Entity{ID: 351, Name: "Fog", Location: 1, Kind: model.KindEvent, Event: &model.EventData{EventType: "fog", RemainingLunes: 3, TargetID: 350}}
	if err := datastore.SaveTurn(ctx, 1, world); err != nil {
		t.Fatal(err)
	}
	checkState(t, ctx, world)
	for _, table := range []string{"game_settings", "unit_states", "place_states", "vehicle_states"} {
		client.AssertDatabaseMissing(table, db.Values{"turn_no": 1})
	}
	client.AssertDatabaseHas("unit_skills", db.Values{"turn_no": 1, "entity_id": 101, "skill_id": 13, "level": 0})
	client.AssertDatabaseMissing("visited_places", db.Values{"turn_no": 1, "entity_id": 101, "place_id": 1})
	if _, err := db.Exec(ctx, `INSERT INTO turns(turn_no) VALUES(2)`); err == nil {
		t.Fatal("accepted two open turns")
	}
	rerun, err := datastore.LoadState(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	rerun.Meta = rerun.Meta.AdvanceCalendar()
	delete(rerun.Entities[101].VisitedPlaces, 1)
	if err := datastore.SaveTurn(ctx, 1, rerun); err == nil {
		t.Fatal("erased a first visit")
	}
	checkState(t, ctx, world)
	rerun.Entities[101].MarkVisited(1)
	if err := datastore.SaveTurn(ctx, 1, rerun); err != nil {
		t.Fatal(err)
	}
	checkState(t, ctx, rerun)
	client.AssertDatabaseMissing("entities", db.Values{"id": 351})
	client.AssertDatabaseMissing("entity_states", db.Values{"turn_no": 1})

	if err := datastore.SaveTurn(ctx, 1, world); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `DELETE FROM turns WHERE turn_no = 1`); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("entities", db.Values{"id": 351})
	client.AssertDatabaseMissing("unit_skills", db.Values{"turn_no": 1})
	client.AssertDatabaseHas("entities", db.Values{"id": 103})
}

func release(t *testing.T, ctx context.Context, turn int) {
	t.Helper()
	if _, err := db.Exec(ctx, `UPDATE turns SET released_at = run_at WHERE turn_no = ?`, turn); err != nil {
		t.Fatal(err)
	}
}

func checkState(t *testing.T, ctx context.Context, want *model.State) {
	t.Helper()
	got, err := datastore.LoadState(ctx, want.Meta.Turn)
	if err != nil {
		t.Fatal(err)
	}
	if got.Meta != want.Meta || len(got.Entities) != len(want.Entities) {
		t.Fatalf("got %+v (%d entities), want %+v (%d entities)", got.Meta, len(got.Entities), want.Meta, len(want.Entities))
	}
	for id, e := range want.Entities {
		if !reflect.DeepEqual(got.Entities[id], e) {
			t.Fatalf("turn %d entity %d: got %+v, want %+v", want.Meta.Turn, id, got.Entities[id], e)
		}
	}
}
