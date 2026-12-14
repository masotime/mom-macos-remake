package game

import (
	"fmt"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func (g *Game) attackWizard(caster, target *player.Player, name string, roll func(int) int) (bool, string) {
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
		return true, fmt.Sprintf("%s loses %d casting skill.", target.Wizard.Name, lost)
	case "Drain Power":
		loss := 0
		for range 10 {
			loss += roll(20) + 1
		}
		loss = min(target.Mana, loss)
		target.Mana -= loss
		return true, fmt.Sprintf("%s loses %d mana.", target.Wizard.Name, loss)
	case "Subversion":
		results := target.Subvert(g.Model.Players)
		if !target.IsHuman() {
			// Do not disclose who the target has met or their scores.
			return true, fmt.Sprintf("Subversion cast on %s.", target.Wizard.Name)
		}
		if len(results) == 0 {
			return true, "Your known relations were unaffected."
		}
		lines := []string{"Your diplomatic standing"}
		for _, change := range results {
			line := fmt.Sprintf("%s   %d to %d", change.Wizard.Wizard.Name, change.Before, change.After)
			if change.TruceEnded {
				line += "  ·  Truce ended"
			}
			lines = append(lines, line)
		}
		return true, strings.Join(lines, "\n")
	}
	return false, ""
}

func (g *Game) strikeWizard(p, target *player.Player, s spellbook.Spell) (bool, string) {
	ok, msg := g.attackWizard(p, target, s.Name, dice.IntN)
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
		target := ai.WizardTarget(p, g.Model.Players, dice.IntN)
		if ok, msg := g.strikeWizard(p, target, s); ok && target.IsHuman() {
			g.Events <- &GameEventNotice{Message: fmt.Sprintf("%s cast %s.\n%s", p.Wizard.Name, s.DisplayName(), msg)}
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
