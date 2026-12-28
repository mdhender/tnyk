package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func createAdminAnswers(email, password, confirmation string) []laraveltest.CommandOption {
	return []laraveltest.CommandOption{
		laraveltest.Answer("What is the administrator's name?", "Wraith"),
		laraveltest.Answer("What is their email address?", email),
		laraveltest.Answer("Choose a password", password),
		laraveltest.Answer("Confirm the password", confirmation),
	}
}

func TestCreatingAnAdministratorInProduction(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production"}))

	client.Command("accounts:create-admin", createAdminAnswers("wraith@example.com", "correct-horse", "correct-horse")...).
		AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"email": "wraith@example.com", "name": "Wraith", "is_administrator": true, "is_gamemaster": false, "is_player": false})
}

func TestCreatedAdministratorCanSignInAndDuplicatesAreRefused(t *testing.T) {
	client := tests.New(t)
	client.Command("accounts:create-admin", createAdminAnswers("wraith@example.com", "correct-horse", "correct-horse")...).
		AssertSuccessful()
	client.Post("/login", url.Values{"email": {"wraith@example.com"}, "password": {"correct-horse"}}).
		AssertRedirect("/dashboard")

	client.Command("accounts:create-admin", createAdminAnswers("wraith@example.com", "other-password", "other-password")...).
		AssertFailed()
	client.Command("accounts:create-admin", createAdminAnswers("second@example.com", "correct-horse", "wrong-horse")...).
		AssertFailed()

	client.AssertDatabaseCount("users", 1)
}
