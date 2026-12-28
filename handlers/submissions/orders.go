package submissions

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/tnyc/datastore"
	"app/tnyc/model"
	"app/tnyc/orders"
)

type orderForm struct {
	Turn   int         `json:"turn"`
	Orders string      `json:"orders"`
	File   *web.Upload `json:"file"`
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlayGames()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("player")
	if err != nil {
		return web.Fail(err)
	}
	player := model.EntityID(id)
	f, err := r.Bind[orderForm]()
	if err != nil {
		return web.Fail(err)
	}
	if f.File != nil {
		if owner, ok := orders.ParsePlayerFilename(f.File.Name); !ok || owner != player {
			return web.Invalid("file", "Choose the p<number>.txt file for this character.")
		}
		if f.Orders != "" {
			return web.Invalid("orders", "Submit either text or a file, not both.")
		}
		file, err := f.File.Open()
		if err != nil {
			return web.Fail(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			return web.Fail(err)
		}
		f.Orders = string(data)
	}
	text := strings.TrimPrefix(f.Orders, "\ufeff")
	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return web.Invalid("orders", "Orders must be UTF-8 text.")
	}
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	text = strings.Join(lines, "\n")
	parsed, err := orders.ParseOrderFile(player, text)
	if err != nil {
		return web.Invalid("orders", err.Error())
	}
	if len(parsed.Blocks) == 0 && len(parsed.Names) == 0 {
		return web.Invalid("orders", "Include an Entity block or a Names entry.")
	}
	return submit(r, f.Turn, "Orders saved.", func(ctx context.Context, user int64, released int) error {
		eligible, err := datastore.OrderSubmissions(ctx, released, f.Turn, user)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(eligible, func(s datastore.OrderSubmission) bool { return s.PlayerID == player }) {
			return web.Errorf(http.StatusNotFound, "Character not found.")
		}
		world, err := datastore.LoadState(ctx, released)
		if err != nil {
			return err
		}
		controls := func(id model.EntityID) bool { return world.Entities[id] != nil && world.UltimateLord(id) == player }
		for _, b := range parsed.Blocks {
			if !controls(b.EntityID) {
				return invalid("orders", "All Entity blocks must belong to this character.")
			}
		}
		for _, n := range parsed.Names {
			if !controls(n.CreatorID) {
				return invalid("orders", "All Names entries must belong to this character.")
			}
		}
		_, err = db.Exec(ctx, `INSERT INTO order_files(turn_no,player_id,orders,submitted_by,submitted_at)
            VALUES(?,?,?,?,?) ON CONFLICT(turn_no,player_id) DO UPDATE SET
            orders=excluded.orders,submitted_by=excluded.submitted_by,submitted_at=excluded.submitted_at`, f.Turn, player, text, user, date.Now(ctx))
		return err
	})
}
