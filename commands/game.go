package commands

import (
	"context"
	"flag"
	"fmt"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/tnyc/datastore"
)

type ImportGame struct{ user int }

func (*ImportGame) Name() string { return "game:import" }
func (*ImportGame) Description() string {
	return "Import a legacy world as released setup and open turn 1"
}

func (*ImportGame) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "folder", Description: "Turn folder containing meta.json, map.json and entities.json", Required: true}}
}

func (cmd *ImportGame) Flags(flags *flag.FlagSet) {
	flags.Func("user", "Also import turn 1 orders and character designs under this existing account `ID`", positiveNumber(&cmd.user))
}

func (cmd *ImportGame) Run(ctx context.Context, c *console.Console) error {
	if err := datastore.ImportGame(ctx, c.Args[0], int64(cmd.user)); err != nil {
		return err
	}
	if cmd.user == 0 {
		c.Infof("Imported the world only. No orders or character designs were imported.")
	}
	c.Successf("Released setup. Turn 1 is open.")
	return nil
}

type turnCommand struct {
	name, description string
	action            func(context.Context, int) error
	turn              int
}

func (cmd *turnCommand) Name() string        { return cmd.name }
func (cmd *turnCommand) Description() string { return cmd.description }

func (cmd *turnCommand) Flags(flags *flag.FlagSet) {
	flags.Func("turn", "Require this turn `number` to be open", positiveNumber(&cmd.turn))
}

func positiveNumber(dst *int) func(string) error {
	return func(value string) error {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			return fmt.Errorf("expected a positive integer")
		}
		*dst = n
		return nil
	}
}

func (cmd *turnCommand) Run(ctx context.Context, c *console.Console) error {
	var turn int
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		turn, err = db.SelectOne[int](ctx, `SELECT coalesce(max(turn_no),0) FROM turns WHERE released_at IS NULL`)
		if err != nil {
			return err
		}
		if turn == 0 {
			return fmt.Errorf("no playable turn is open; initialize the game with game:import")
		}
		if cmd.turn != 0 && cmd.turn != turn {
			return fmt.Errorf("turn %d is not open; the open turn is %d", cmd.turn, turn)
		}
		return cmd.action(ctx, turn)
	})
	if err != nil {
		return err
	}
	c.Successf("%s completed for turn %d.", cmd.name, turn)
	return nil
}
