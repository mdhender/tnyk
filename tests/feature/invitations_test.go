package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func invite(t *testing.T, client *laraveltest.Client, values url.Values) string {
	t.Helper()

	administrator := client.Create(factories.User.State(factories.Administrator))
	emails := mailtest.New(client)

	client.ActingAs(&administrator).Post("/admin/invitations", values).AssertRedirect("/admin/invitations")

	var token string
	emails.AssertSent(func(m mails.UserInvitation, email *mail.Email) bool {
		token = m.Token

		return email.HasTo(values.Get("email"))
	})

	client.Post("/logout", nil).AssertGuest()

	return token
}

func TestAnInvitedUserCanCreateTheirAccount(t *testing.T) {
	client := tests.New(t)
	token := invite(t, client, url.Values{
		"email":         {"New.GM@example.com"},
		"is_gamemaster": {"true"},
		"is_player":     {"true"},
	})

	client.Get("/invitations/"+token).
		AssertOK().
		AssertInertia("Invitations/Accept").
		AssertProp("email", "new.gm@example.com").
		AssertProp("roles.is_gamemaster", true)

	client.Post("/invitations/"+token, url.Values{
		"name":                  {"New GM"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"email":            "new.gm@example.com",
		"is_administrator": false,
		"is_gamemaster":    true,
		"is_player":        true,
	})

	client.Post("/logout", nil)
	client.Get("/invitations/" + token).AssertStatus(410)
}

func TestInvitationsExpire(t *testing.T) {
	client := tests.New(t)
	token := invite(t, client, url.Values{"email": {"late@example.com"}, "is_player": {"true"}})

	client.Travel(8 * 24 * time.Hour)

	client.Get("/invitations/" + token).AssertStatus(410)
}

func TestInvitationsNeedARoleAndAnUnusedEmail(t *testing.T) {
	client := tests.New(t)
	administrator := client.Create(factories.User.State(factories.Administrator))

	client.ActingAs(&administrator).
		Post("/admin/invitations", url.Values{"email": {"nobody@example.com"}}).
		AssertInvalid("roles")
	client.ActingAs(&administrator).
		Post("/admin/invitations", url.Values{"email": {administrator.Email}, "is_player": {"true"}}).
		AssertInvalid("email")

	client.AssertDatabaseEmpty("invitations")
}

func TestAdministratorsCanRevokeInvitations(t *testing.T) {
	client := tests.New(t)
	token := invite(t, client, url.Values{"email": {"revoked@example.com"}, "is_player": {"true"}})
	administrator := client.Create(factories.User.State(factories.Administrator))

	client.ActingAs(&administrator).Delete("/admin/invitations/1").AssertRedirect("/admin/invitations")
	client.Post("/logout", nil)

	client.Get("/invitations/" + token).AssertNotFound()
}
