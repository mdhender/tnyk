package commands

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateAdmin creates an administrator, which is how a fresh invite-only
// installation gets its first account.
type CreateAdmin struct{}

func (*CreateAdmin) Name() string        { return "accounts:create-admin" }
func (*CreateAdmin) Description() string { return "Create an administrator account" }

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "What is the administrator's name?", console.Required())
	if err != nil {
		return err
	}

	email, err := c.Ask(ctx, "What is their email address?",
		console.Required(),
		console.Validate(func(email string) error {
			if _, err := mail.ParseAddress(email); err != nil {
				return errors.New("Enter an email address.")
			}

			return nil
		}),
	)
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "Choose a password",
		console.Required(),
		console.Validate(func(password string) error {
			if len(password) < 8 {
				return errors.New("Use at least 8 characters.")
			}

			return nil
		}),
	)
	if err != nil {
		return err
	}

	confirmation, err := c.Secret(ctx, "Confirm the password", console.Required())
	if err != nil {
		return err
	}
	if confirmation != password {
		c.Errorf("The passwords don't match.")

		return console.Exit(1)
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	now := date.Now(ctx)
	user := models.User{
		Name:            name,
		Email:           email,
		EmailVerifiedAt: &now,
		Password:        hashed,
	}
	user.SetRoles(models.Roles{IsAdministrator: true})

	err = model.Create(ctx, &user)
	if db.IsUniqueViolation(err) {
		c.Errorf("An account with the email address %s already exists.", email)

		return console.Exit(1)
	}
	if err != nil {
		return fmt.Errorf("create %s: %w", email, err)
	}

	c.Successf("Created the administrator %s.", email)

	return nil
}
