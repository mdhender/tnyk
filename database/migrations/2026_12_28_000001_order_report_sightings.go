package migrations

import (
	"context"
	_ "embed"
	"fmt"

	"go.laravel.com/db"
)

//go:embed reports.sql
var reportsSQL string

func orderReportSightings(ctx context.Context) error {
	// The original tables had no writer and their keys cannot represent repeat visits.
	used, err := db.SelectOne[bool](ctx, `SELECT EXISTS(SELECT 1 FROM place_sightings)
		OR EXISTS(SELECT 1 FROM exit_sightings) OR EXISTS(SELECT 1 FROM occupant_sightings)`)
	if err != nil {
		return err
	}
	if used {
		return fmt.Errorf("cannot replace nonempty unsequenced sighting tables")
	}
	_, err = db.Exec(ctx, reportsSQL)
	return err
}
