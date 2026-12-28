package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestSeedingAccountsAssignsRolesAndCanRunAgain(t *testing.T) {
	client := tests.New(t)

	client.Command("accounts:seed --count=5").AssertSuccessful()
	client.Command("accounts:seed --count=5").AssertSuccessful()

	client.AssertDatabaseCount("users", 5)
	client.AssertDatabaseHas("users", db.Values{"email": "acct01@example.com", "is_administrator": true, "is_gamemaster": false, "is_player": false})
	client.AssertDatabaseHas("users", db.Values{"email": "acct02@example.com", "is_administrator": false, "is_gamemaster": true, "is_player": false})
	client.AssertDatabaseHas("users", db.Values{"email": "acct03@example.com", "is_administrator": false, "is_gamemaster": true, "is_player": true})
	client.AssertDatabaseHas("users", db.Values{"email": "acct04@example.com", "is_administrator": false, "is_gamemaster": false, "is_player": true})

	client.Post("/login", url.Values{"email": {"acct01@example.com"}, "password": {"something.simple"}}).
		AssertRedirect("/dashboard")
}

func TestSeedingAccountsIsRefusedInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	client.Command("accounts:seed").AssertFailed()

	client.AssertDatabaseEmpty("users")
}

func TestTheDevLoginRouteSignsInByEmailOrIDWhenLocal(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))
	client.Command("accounts:seed --count=3").AssertSuccessful()

	client.Get("/dev/login/acct02@example.com").AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertProp("auth.user.email", "acct02@example.com")

	client.Get("/dev/login/1").AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertProp("auth.user.email", "acct01@example.com")

	client.Get("/dev/login/nobody@example.com").AssertNotFound()
}
