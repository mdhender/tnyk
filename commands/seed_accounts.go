package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const seededAccountPassword = "something.simple"

// SeedAccounts creates the acctNN@example.com accounts for development and testing.
type SeedAccounts struct {
	count int
}

func (*SeedAccounts) Name() string { return "accounts:seed" }
func (*SeedAccounts) Description() string {
	return "Create acctNN@example.com accounts for development and testing"
}

func (cmd *SeedAccounts) Flags(flags *flag.FlagSet) {
	flags.IntVar(&cmd.count, "count", 10, "The `number` of accounts to create, from 3 to 99")
}

func (cmd *SeedAccounts) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env == config.Production {
		c.Errorf("Refusing to seed accounts with a known password in production.")

		return console.Exit(1)
	}
	if cmd.count < 3 || cmd.count > 99 {
		c.Errorf("--count must be between 3 and 99.")

		return console.Exit(2)
	}

	password, err := hash.Make(ctx, seededAccountPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	now := date.Now(ctx)
	rows := make([][]string, 0, cmd.count)
	for n := 1; n <= cmd.count; n++ {
		email := fmt.Sprintf("acct%02d@example.com", n)
		roles := seededAccountRoles(n)

		_, _, err := model.UpdateOrCreate[models.User](ctx,
			db.Values{"email": email},
			db.Values{
				"name":              fmt.Sprintf("Account %02d", n),
				"password":          password,
				"email_verified_at": now,
				"is_administrator":  roles.IsAdministrator,
				"is_gamemaster":     roles.IsGamemaster,
				"is_player":         roles.IsPlayer,
			},
		)
		if err != nil {
			return fmt.Errorf("seed %s: %w", email, err)
		}

		rows = append(rows, []string{email, fmt.Sprint(roles.List())})
	}

	c.Table([]string{"Email", "Roles"}, rows)
	c.Successf("Seeded %d accounts with the password %q.", cmd.count, seededAccountPassword)

	return nil
}

func seededAccountRoles(n int) models.Roles {
	switch n {
	case 1:
		return models.Roles{IsAdministrator: true}
	case 2:
		return models.Roles{IsGamemaster: true}
	case 3:
		return models.Roles{IsGamemaster: true, IsPlayer: true}
	default:
		return models.Roles{IsPlayer: true}
	}
}
