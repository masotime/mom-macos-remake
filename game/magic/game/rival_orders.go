package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// AI infusions triple the already discounted price. Computing the discount
// on the larger counter cost would round differently. The order, item and
// both amounts live on the wizard and survive a mid-cast save.
func (g *Game) orderRivalSpell(p *player.Player, s spellbook.Spell) {
	if s.Invalid() || p.CastingSpell.Valid() || p.MagicSuspended() {
		return
	}
	switch s.Name {
	case "Enchant Item", "Create Artifact":
		limit := 1000
		if s.Name == "Create Artifact" {
			limit = 30000
		}
		item := g.rollArtifact(p.Wizard, limit, s.Name)
		if item == nil {
			return
		}
		s.OverrideCost = item.Cost
		p.OrderSpell(s)
		p.CreateArtifact = item
	default:
		p.OrderSpell(s)
		if s.IsVariableCost() {
			p.CastingCost *= 3
			p.CastingSpell.OverrideCost = s.CastCost * 3
		}
	}
	if p.CastingSpell.IsSpellOfMastery() {
		g.Model.startMastery(p)
		if g.Events != nil {
			g.Events <- &GameEventInvokeRoutine{Routine: func(yield coroutine.YieldFunc) { g.showMastery(yield, p) }}
		}
	}
}

func (g *Game) planRivalMagic(p *player.Player, hadOrder bool) {
	if p.CastingSpell.Invalid() {
		g.orderRivalSpell(p, ai.ChooseOrder(p, g.Model, dice.IntN))
		// The original completion branch selects once and falls through to
		// the normal idle branch if the first choice didn't result in an order.
		if hadOrder && p.CastingSpell.Invalid() {
			g.orderRivalSpell(p, ai.ChooseOrder(p, g.Model, dice.IntN))
		}
	}
	if ai.ReviewGlobals(p) {
		for _, v := range g.Model.Players {
			v.UpdateUnrest()
		}
		p.UpdateFogVisibility()
		g.RefreshUI()
	}
}
