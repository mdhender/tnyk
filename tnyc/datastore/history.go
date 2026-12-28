package datastore

import (
	"context"

	"go.laravel.com/db"

	"app/tnyc/model"
)

type ReportChoice struct {
	TurnNo   int            `json:"turn"`
	PlayerID model.EntityID `json:"character"`
	Name     string         `json:"name"`
}

// Compare the account only after finding the latest assignment, including revocations.
func ReleasedReports(ctx context.Context, userID int64) ([]ReportChoice, error) {
	return db.Select[ReportChoice](ctx, `
		SELECT s.turn_no, s.player_id, s.name
		FROM report_sections s JOIN turns t ON t.turn_no = s.turn_no
		WHERE t.released_at IS NOT NULL AND s.entity_id = s.player_id
		AND (
			SELECT a.user_id FROM player_accounts a
			WHERE a.player_id = s.player_id AND a.turn_no <= s.turn_no
			ORDER BY a.turn_no DESC LIMIT 1
		) = ?
		ORDER BY s.turn_no DESC, s.player_id`, userID)
}
