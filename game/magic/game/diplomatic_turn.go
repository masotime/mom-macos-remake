package game

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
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
	model.empireReactions()
	for i, p := range model.Players {
		for _, other := range model.Players[i+1:] {
			p.UpdateRelationsWith(other, turn, difficulty)
		}
	}
	for _, offer := range diplomacy.Negotiate(model, model.Players) {
		select {
		case model.Events <- &GameEventDiplomacy{Envoy: offer, Player: model.Players[0], Enemy: offer.Rival}:
		default:
		}
	}
	for i, p := range model.Players {
		for _, other := range model.Players[i+1:] {
			p.RecoverInterestWith(other)
		}
	}
}

func (model *GameModel) empireReactions() {
	if len(model.Players) < 2 || !model.Players[0].IsHuman() {
		return
	}
	human := model.Players[0]
	strength := human.LatestWizardPower().Army
	for _, other := range model.Players[1:] {
		if other.IsNeutral() || other.Defeated || other.Banished {
			continue
		}
		army := other.LatestWizardPower().Army
		if army > 0 && army < strength && 1+dice.IntN(100) >= strength*50/army && dice.IntN(20) == 0 {
			other.AdjustDiplomaticRelation(human, -10)
		}
	}
	land := model.Settings.LandSize
	excess := len(human.Cities) - 3*(land+1)
	if model.TurnNumber%2 != 0 || excess <= 0 {
		return
	}
	for _, p := range model.Players {
		if p.IsNeutral() || p.Defeated || p.Banished || dice.IntN(4) != 0 {
			continue
		}
		penalty := 4 * ((excess / max(1, land+6-int(model.Settings.Difficulty))) * (1 + dice.IntN(4)) / 3)
		if p.IsAI() {
			penalty /= 2
		}
		for other, r := range p.PlayerRelations {
			if r.Treaty != data.TreatyAlliance {
				other.AdjustDiplomaticRelation(p, -min(15, penalty))
			}
		}
	}
}
