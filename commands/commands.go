package commands

import (
	laravel "go.laravel.com"

	"app/tnyc/datastore"
)

var All = []laravel.Command{
	&CreateAdmin{},
	&ImportGame{},
	&Inspire{},
	&SeedAccounts{},
	&turnCommand{name: "turn:run", description: "Run or rerun the open turn from the last released world", action: datastore.RunTurn},
	&turnCommand{name: "turn:discard", description: "Discard open results and keep orders and character designs", action: datastore.DiscardTurn},
	&turnCommand{name: "turn:release", description: "Release completed results and open the next turn", action: datastore.ReleaseTurn},
}
