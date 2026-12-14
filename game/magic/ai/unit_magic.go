package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Prefer the most valuable field army, falling back to the capital garrison.
// The ranking within that army uses printed upkeep, before retort discounts.
func UnitTarget(p *player.Player, s spellbook.Spell) units.StackUnit {
	var army *player.UnitStack
	best := 0
	for _, stack := range p.Stacks {
		if p.FindCity(stack.X(), stack.Y(), stack.Plane()) != nil {
			continue
		}
		if v := stackCombatStrength(stack); v > best {
			army, best = stack, v
		}
	}
	if army == nil {
		if fort := p.FindFortressCity(); fort != nil {
			army = p.FindStack(fort.X, fort.Y, fort.Plane)
		}
	}
	if army == nil {
		return nil
	}
	best = 0
	var target units.StackUnit
	for _, u := range army.Units() {
		raw := u.GetRawUnit()
		if u.IsTransport() || raw.HasAbility(data.AbilityCreateOutpost) || raw.HasAbility(data.AbilityMeld) || !units.AcceptsOverlandSpell(u, s) {
			continue
		}
		switch s.Name {
		case "Giant Strength", "Eldritch Weapon", "Flame Blade", "Holy Weapon", "Chaos Channels":
			if raw.Race == data.RaceFantastic {
				continue
			}
		case "Spell Lock":
			if raw.Race != data.RaceFantastic {
				continue
			}
		case "Water Walking", "Flight", "Planar Travel":
			if raw.Flying || raw.Swimming {
				continue
			}
		case "Lycanthropy":
			if raw.LbxFile == units.BarbarianSwordsmen.LbxFile && raw.Index <= units.BarbarianSwordsmen.Index {
				continue
			}
		}
		score := raw.UpkeepGold + raw.UpkeepMana
		if score > best {
			best, target = score, u
		}
	}
	return target
}
