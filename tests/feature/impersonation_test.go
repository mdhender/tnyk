package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestAdministratorsCanImpersonateAndStop(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))
	player := client.Create(factories.User)

	client.ActingAs(&administrator).
		Post(client.Route("admin.users.impersonation.store", &player), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&player)

	client.Get("/dashboard").
		AssertProp("auth.user.id", player.ID).
		AssertProp("auth.impersonator.id", administrator.ID)
	client.Get("/admin/users").AssertForbidden()

	client.Delete("/impersonation").
		AssertRedirect("/admin/users").
		AssertAuthenticatedAs(&administrator)

	client.Get("/admin/users").AssertOK().AssertProp("auth.impersonator", nil)
}

func TestLoggingOutWhileImpersonatingReturnsToTheAdministrator(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))
	gamemaster := client.Create(factories.User.State(factories.Gamemaster))

	client.ActingAs(&administrator).
		Post(client.Route("admin.users.impersonation.store", &gamemaster), nil).
		AssertAuthenticatedAs(&gamemaster)

	client.Post("/logout", nil).
		AssertRedirect("/admin/users").
		AssertAuthenticatedAs(&administrator)

	client.Get("/admin/users").AssertOK()

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestAdministratorsCannotBeImpersonated(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))
	other := client.Create(factories.User.State(factories.Administrator))

	client.ActingAs(&administrator).
		Post(client.Route("admin.users.impersonation.store", &other), nil).
		AssertForbidden()
	client.ActingAs(&administrator).
		Post(client.Route("admin.users.impersonation.store", &administrator), nil).
		AssertForbidden()
}

func TestImpersonationsCannotBeNested(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))
	player := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&administrator).Post(client.Route("admin.users.impersonation.store", &player), nil)

	client.Post(client.Route("admin.users.impersonation.store", &other), nil).AssertForbidden()
	client.Get("/dashboard").AssertProp("auth.user.id", player.ID)
}

func TestStoppingAnImpersonationRequiresOne(t *testing.T) {
	client := tests.New(t)
	player := client.Create(factories.User)

	client.ActingAs(&player).Delete("/impersonation").AssertForbidden()
}
