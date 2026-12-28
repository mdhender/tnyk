package migrations

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

//go:embed corrections.sql
var correctionsSQL string

func addCorrections(ctx context.Context) error {
	if _, err := db.Exec(ctx, correctionsSQL); err != nil {
		return err
	}
	for _, table := range []string{"order_files", "character_designs", "character_design_skills", "corrections"} {
		for _, event := range []string{"INSERT", "UPDATE", "DELETE"} {
			row := "NEW"
			if event == "DELETE" {
				row = "OLD"
			}
			turn := row + ".turn_no"
			if table == "character_design_skills" {
				turn = "(SELECT turn_no FROM character_designs WHERE id = " + row + ".design_id)"
			}
			if _, err := db.Exec(ctx, fmt.Sprintf(`CREATE TRIGGER stale_%s_%s AFTER %s ON %s BEGIN
    UPDATE turns SET stale = 1 WHERE turn_no = %s AND run_at IS NOT NULL AND released_at IS NULL;
   END`, table, strings.ToLower(event), event, table, turn)); err != nil {
				return err
			}
		}
	}
	return nil
}
