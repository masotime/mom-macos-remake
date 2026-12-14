package game

import (
	"fmt"
	"math/rand/v2"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func attackWizard(caster, target *player.Player, name string, roll func(int) int) (bool, string) {
	if target == nil || target == caster || target.Defeated || target.IsNeutral() || caster.IsHuman() && target.Banished {
		return false, ""
	}
	switch name {
	case "Spell Blast":
		price := target.SpellBlastPrice(caster.IsAI())
		if !target.CastingSpell.Valid() || price > caster.Mana {
			return false, ""
		}
		caster.Mana = min(player.ReserveLimit, caster.Mana-price)
		interrupted := target.CastingSpell
		target.InterruptCastingSpell()
		if interrupted.Name == "Spell of Return" {
			target.OrderSpell(interrupted)
		}
		return true, fmt.Sprintf("%s lost all progress on %s.", target.Wizard.Name, interrupted.DisplayName())
	case "Cruel Unminding":
		lost := target.ReduceCastingSkill(max(1, target.ComputeCastingSkill()*(roll(10)+1)/100))
		return true, fmt.Sprintf("%s loses %d points of casting ability.", target.Wizard.Name, lost)
	case "Drain Power":
		loss := 0
		for range 10 {
			loss += roll(20) + 1
		}
		loss = min(target.Mana, loss)
		target.Mana -= loss
		return true, fmt.Sprintf("%s loses %d mana.", target.Wizard.Name, loss)
	case "Subversion":
		target.Subvert()
		return true, fmt.Sprintf("%s has been subverted.", target.Wizard.Name)
	}
	return false, ""
}

func (g *Game) strikeWizard(p, target *player.Player, s spellbook.Spell) (bool, string) {
	ok, msg := attackWizard(p, target, s.Name, dice.IntN)
	if ok {
		g.completedMagic(p, s)
	}
	return ok, msg
}

// These targets are chosen when the order completes. An AI cast never
// opens a targeting screen on behalf of the human.
func (g *Game) resolveRivalMagic(p *player.Player, s spellbook.Spell, power int) bool {
	switch s.Name {
	case "Spell Blast", "Cruel Unminding", "Drain Power", "Subversion":
		target := ai.WizardTarget(p, g.Model.Players, rand.IntN)
		if ok, msg := g.strikeWizard(p, target, s); ok && target.IsHuman() {
			g.Events <- &GameEventNotice{Message: fmt.Sprintf("%s cast %s. %s", p.Wizard.Name, s.DisplayName(), msg)}
			g.RefreshUI()
		}
		return true
	case "Disjunction", "Disjunction True", "Spell Binding":
		owner, e := ai.GlobalTarget(p, g.Model.Players, s.Name == "Spell Binding")
		if owner != nil && g.dispelGlobal(p, s, power, owner, e) && owner.IsHuman() {
			g.Events <- &GameEventNotice{Message: fmt.Sprintf("%s cast %s on your %s.", p.Wizard.Name, s.DisplayName(), e.String())}
		}
		return true
	}
	return false
}
