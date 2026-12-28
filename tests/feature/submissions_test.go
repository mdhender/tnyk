package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
	"app/tnyc/datastore"
)

func TestSubmissionsRequirePlayer(t *testing.T) {
	c := tests.New(t)
	gm := c.Create(factories.User.State(factories.Gamemaster))
	player := c.Create(factories.User)
	c.Get("/player/submissions").AssertRedirect("/login")
	c.ActingAs(&gm).Get("/player/submissions").AssertForbidden()
	c.ActingAs(&gm).Post("/player/designs", nil).AssertForbidden()
	c.ActingAs(&gm).Delete("/player/designs/1").AssertForbidden()
	c.ActingAs(&gm).Put("/player/orders/101", nil).AssertForbidden()
	c.ActingAs(&player).Get("/player/submissions").AssertProp("open", nil)
}

func TestSubmissionsDesigns(t *testing.T) {
	c := tests.New(t)
	player := c.Create(factories.User)
	other := c.Create(factories.User)
	if err := datastore.ImportGame(c.Context(), "../../tnyc/datastore/testdata/turn-0000", 0); err != nil {
		t.Fatal(err)
	}
	form := map[string]any{"turn": 1, "name": "Aric", "armor": 3, "attitude": 2, "start_location": "capital",
		"skills":  []map[string]int{{"id": 13, "level": 10}, {"id": 15, "level": 9}, {"id": 11, "level": 6}},
		"user_id": other.ID, "entity_id": 201, "location_id": 999, "id": 101}
	c.ActingAs(&player).PostJSON("/player/designs", form).AssertRedirect("/player/submissions")
	c.AssertDatabaseHas("character_designs", db.Values{"user_id": player.ID, "name": "Aric", "entity_id": nil, "location_id": nil})
	id, err := db.SelectOne[int64](c.Context(), `SELECT id FROM character_designs WHERE name='Aric'`)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/player/designs/%d", id)
	c.ActingAs(&player).Get("/player/submissions").AssertInertia("Submissions").
		AssertProp("designs.0.design_id", id).AssertPropCount("designs.0.skills", 3).AssertPropCount("players", 0)
	c.ActingAs(&other).Get("/player/submissions").AssertPropCount("designs", 0)
	form["name"] = "aRIC"
	c.ActingAs(&other).PostJSON("/player/designs", form).AssertInvalid("name")
	form["design_id"] = id
	c.ActingAs(&other).PostJSON("/player/designs", form).AssertNotFound()
	c.ActingAs(&other).DeleteJSON(path, map[string]int{"turn": 1}).AssertNotFound()
	form["name"] = "conan"
	c.ActingAs(&player).PostJSON("/player/designs", form).AssertInvalid("name")
	form["name"] = "Aric the Brave"
	form["skills"] = []map[string]int{{"id": 13, "level": 10}}
	c.ActingAs(&player).PostJSON("/player/designs", form).AssertInvalid("design")
	c.AssertDatabaseCount("character_design_skills", 3)
	form["skills"] = []map[string]int{{"id": 2, "level": 10}, {"id": 3, "level": 10}, {"id": 4, "level": 5}}
	form["turn"] = 2
	c.ActingAs(&player).PostJSON("/player/designs", form).AssertInvalid("turn")
	c.ActingAs(&player).DeleteJSON(path, map[string]int{"turn": 2}).AssertInvalid("turn")
	form["turn"] = 1
	c.ActingAs(&player).PostJSON("/player/designs", form).AssertRedirect("/player/submissions")
	c.AssertDatabaseHas("character_designs", db.Values{"id": id, "name": "Aric the Brave"})
	c.AssertDatabaseMissing("character_design_skills", db.Values{"design_id": id, "skill_id": 13})
	c.ActingAs(&player).DeleteJSON(path, map[string]int{"turn": 1}).AssertRedirect("/player/submissions")
	c.AssertDatabaseCount("character_designs", 0)
	c.AssertDatabaseCount("character_design_skills", 0)
}

func TestSubmissionsOrders(t *testing.T) {
	c := tests.New(t)
	player := c.Create(factories.User)
	other := c.Create(factories.User)
	ctx := c.Context()
	if err := datastore.ImportGame(ctx, "../../tnyc/datastore/testdata/turn-0000", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO player_accounts(player_id,turn_no,user_id) VALUES(101,0,?),(201,0,?),(101,1,?),(102,0,?)`, player.ID, other.ID, other.ID, player.ID); err != nil {
		t.Fatal(err)
	}
	const path = "/player/orders/101"
	form := url.Values{"turn": {"1"}, "orders": {"Entity 102\nMOVE 1"}, "player_id": {"201"}}
	c.ActingAs(&player).Get("/player/submissions").AssertPropCount("players", 1).AssertProp("players.0.player_id", 101)
	c.ActingAs(&other).Put(path, form).AssertNotFound()
	c.ActingAs(&player).Put("/player/orders/102", form).AssertNotFound()
	c.ActingAs(&player).Put(path, form).AssertRedirect("/player/submissions")
	c.AssertDatabaseHas("order_files", db.Values{"turn_no": 1, "player_id": 101, "submitted_by": player.ID, "orders": form.Get("orders")})
	for _, bad := range []string{"bad file", "Entity invalid", "Entity 201\ncancel", "Names: 201 Guard", "Entity 101\ncancel\nEntity 999"} {
		c.ActingAs(&player).Put(path, url.Values{"turn": {"1"}, "orders": {bad}}).AssertInvalid("orders")
	}
	upload := url.Values{"_method": {"PUT"}, "turn": {"1"}}
	file := webtest.File{Field: "file", Name: "p201.txt", Content: []byte("\ufeffEntity 101   \r\ncancel\t\r\n")}
	c.ActingAs(&player).Upload(path, upload, file).AssertInvalid("file")
	file.Name = "p101.txt"
	c.ActingAs(&player).Upload(path, upload, file).AssertRedirect("/player/submissions")
	c.AssertDatabaseCount("order_files", 1)
	c.ActingAs(&player).Get("/player/submissions").AssertProp("players.0.orders", "Entity 101\ncancel\n")
	if _, err := db.Exec(ctx, `UPDATE turns SET run_at=CURRENT_TIMESTAMP,released_at=CURRENT_TIMESTAMP WHERE turn_no=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO turns(turn_no) VALUES(2)`); err != nil {
		t.Fatal(err)
	}
	c.ActingAs(&player).Put(path, form).AssertInvalid("turn")
	form.Set("turn", "2")
	c.ActingAs(&player).Put(path, form).AssertNotFound()
	c.ActingAs(&other).Get("/player/submissions").AssertPropCount("players", 2).AssertProp("players.0.orders", "")
}
