package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.email", user.Email)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestSharedPropsDescribeWhatEachRoleCanDo(t *testing.T) {
	client := tests.New(t)
	both := client.Create(factories.User.State(factories.GamemasterAndPlayer))

	client.ActingAs(&both).Get("/dashboard").
		AssertProp("auth.can.manageApp", false).
		AssertProp("auth.can.manageGames", true).
		AssertProp("auth.can.playGames", true)
}

func TestTheDevLoginRouteIsNotRegisteredOutsideLocal(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/dev/login/" + user.Email).AssertNotFound().AssertGuest()
}
