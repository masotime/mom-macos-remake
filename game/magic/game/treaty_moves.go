package game

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

func (model *GameModel) protectedTarget(attacker *player.Player, x, y int, plane data.Plane) *player.Player {
	for _, other := range model.Players {
		if other == attacker || other.Defeated || other.IsNeutral() {
			continue
		}
		if !other.ProtectedFrom(attacker) && !(attacker.IsHuman() && attacker.ProtectedFrom(other)) {
			continue
		}
		if other.FindCity(x, y, plane) != nil || other.FindStack(x, y, plane) != nil {
			return other
		}
	}
	return nil
}

func (game *Game) confirmTreatyBreach(yield coroutine.YieldFunc, other *player.Player) bool {
	done, accept := false, false
	message := fmt.Sprintf("Attacking %s will break your agreement and start a war. Proceed?", other.Wizard.Name)
	game.HudUI.AddElements(ui.MakeConfirmDialogWithLayer(game.HudUI, game.Cache, &game.ImageCache, 1, message, true,
		func() { done = true; accept = true }, func() { done = true }))
	for !done {
		if yield() != nil {
			return false
		}
		game.Counter++
		game.HudUI.StandardUpdate()
	}
	return accept
}
