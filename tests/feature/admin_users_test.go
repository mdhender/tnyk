package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestOnlyAdministratorsCanManageUsers(t *testing.T) {
	client := tests.New(t)
	gamemaster := client.Create(factories.User.State(factories.Gamemaster))
	player := client.Create(factories.User)

	client.ActingAs(&gamemaster).Get("/admin/users").AssertForbidden()
	client.ActingAs(&gamemaster).Get("/admin/invitations").AssertForbidden()
	client.ActingAs(&gamemaster).
		Patch(client.Route("admin.users.update", &player), url.Values{"is_administrator": {"true"}}).
		AssertForbidden()
	client.ActingAs(&gamemaster).
		Post(client.Route("admin.users.impersonation.store", &player), nil).
		AssertForbidden()

	client.AssertDatabaseHas("users", db.Values{"id": player.ID, "is_administrator": false})
}

func TestAdministratorsCanMakeAGamemasterWhoIsAlsoAPlayer(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))
	player := client.Create(factories.User)

	client.ActingAs(&administrator).Get("/admin/users").
		AssertOK().
		AssertInertia("Admin/Users/Index").
		AssertPropCount("users", 2)

	client.ActingAs(&administrator).
		Patch(client.Route("admin.users.update", &player), url.Values{
			"is_gamemaster": {"true"},
			"is_player":     {"true"},
		}).
		AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"id":               player.ID,
		"is_administrator": false,
		"is_gamemaster":    true,
		"is_player":        true,
	})
}

func TestEveryAccountKeepsAtLeastOneRole(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))
	player := client.Create(factories.User)

	client.ActingAs(&administrator).
		Patch(client.Route("admin.users.update", &player), nil).
		AssertInvalid("roles")

	client.AssertDatabaseHas("users", db.Values{"id": player.ID, "is_player": true})
}

func TestAdministratorsCannotRemoveTheirOwnAdministratorRole(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))

	client.ActingAs(&administrator).
		Patch(client.Route("admin.users.update", &administrator), url.Values{"is_player": {"true"}}).
		AssertInvalid("roles")

	client.AssertDatabaseHas("users", db.Values{"id": administrator.ID, "is_administrator": true})
}
