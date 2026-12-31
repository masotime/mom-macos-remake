package game

import (
	"fmt"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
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

func attackTreaty(attacker, defender *player.Player) data.TreatyType {
	if r := defender.PlayerRelations[attacker]; r != nil && (r.Treaty == data.TreatyPact || r.Treaty == data.TreatyAlliance) {
		return r.Treaty
	}
	return data.TreatyNone
}

func (model *GameModel) confirmedAttack(attacker, defender *player.Player) {
	// A peace counter protects against AI action. Only pacts and alliances
	// count as broken agreements here. A city capture can declare war later.
	if attackTreaty(attacker, defender) != data.TreatyNone {
		defender.ReactToIncident(attacker, dialogue.Message{Group: dialogue.Broken}, -40, model.TurnNumber, int(model.GetDifficulty()))
		defender.BreakTreaty(attacker)
	}
}

func (game *Game) confirmTreatyBreach(yield coroutine.YieldFunc, other *player.Player) bool {
	done, accept := false, false
	message := fmt.Sprintf("You are at peace with %s. Attacking may lead to war. Proceed?", other.Wizard.Name)
	if treaty := attackTreaty(game.Model.GetHumanPlayer(), other); treaty != data.TreatyNone {
		message = fmt.Sprintf("Attacking %s will break your %s and may lead to war. Proceed?", other.Wizard.Name, treaty)
	}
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
