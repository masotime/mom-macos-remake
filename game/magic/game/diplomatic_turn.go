package game

import (
	"cmp"
	"slices"
)

// Keep bookkeeping for unknown wizards separate from the discovery events.
func (model *GameModel) AdvanceDiplomacy() {
	turn, difficulty := model.TurnNumber, int(model.Settings.Difficulty)
	for _, caster := range model.Players {
		if caster.IsNeutral() || caster.Defeated || caster.Banished {
			continue
		}
		globals := slices.SortedFunc(slices.Values(caster.GlobalEnchantments.Values()), cmp.Compare)
		for _, observer := range model.Players {
			if observer == caster || observer.IsNeutral() || observer.Banished || observer.Defeated {
				continue
			}
			if caster.CastingSpell.Name == "Spell of Mastery" {
				observer.AdjustDiplomaticRelation(caster, -25)
			}
			for _, e := range globals {
				observer.ReactToGlobal(caster, e, true, turn, difficulty)
			}
		}
	}
	for i, p := range model.Players {
		for _, other := range model.Players[i+1:] {
			p.UpdateRelationsWith(other, turn, difficulty)
		}
	}
}
