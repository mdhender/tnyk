package datastore

import (
	"context"

	"go.laravel.com/db"

	"app/tnyc/model"
)

type OrderSubmission struct {
	PlayerID model.EntityID `json:"player_id"`
	Name     string         `json:"name"`
	Orders   string         `json:"orders"`
}

// OrderSubmissions uses released ownership and unit state, never provisional results.
func OrderSubmissions(ctx context.Context, released, open int, userID int64) ([]OrderSubmission, error) {
	return db.Select[OrderSubmission](ctx, `SELECT a.player_id, e.name, coalesce(f.orders,'') AS orders
        FROM `+latest("player_accounts", "player_id")+` a
        JOIN `+latest("entity_states", "entity_id")+` e ON e.entity_id = a.player_id
        JOIN `+latest("unit_states", "entity_id")+` u ON u.entity_id = a.player_id
        LEFT JOIN order_files f ON f.turn_no = ? AND f.player_id = a.player_id
        WHERE a.user_id = ? AND e.is_active AND e.lord IN (0, a.player_id)
          AND u.is_player AND NOT u.is_dead AND u.count > 0
        ORDER BY a.player_id`, released, released, released, open, userID)
}
