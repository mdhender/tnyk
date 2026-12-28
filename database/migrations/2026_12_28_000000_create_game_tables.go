package migrations

import (
	"context"
	_ "embed"

	"go.laravel.com/db"
)

//go:embed game.sql
var gameSQL string

func createGameTables(ctx context.Context) error {
	_, err := db.Exec(ctx, gameSQL)
	return err
}
