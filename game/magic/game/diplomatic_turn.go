package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// Preserve slot order and the original number of wizards. Eliminated
// rivals still count for the two-wizard dialogue rule, raiders do not.
func (model *GameModel) DiplomaticPlayers() []*player.Player {
	var wizards []*player.Player
	for _, p := range model.Players {
		if !p.IsNeutral() {
			wizards = append(wizards, p)
		}
	}
	return wizards
}

// Apply the diplomatic cost when the order is issued, independent of
// whether or when a player sees the warning.
func (model *GameModel) startMastery(caster *player.Player) {
	for _, other := range model.GetEnemies(caster) {
		other.ReactToMastery(caster, false, model.TurnNumber, int(model.GetDifficulty()))
	}
}

// The order matters. Each spell sees the opinion left by its predecessor.
// Zero-impact enchantments omitted from the 1.31 monthly loop stay silent.
var reactionOrder = [...]data.Enchantment{
	data.EnchantmentEternalNight, data.EnchantmentEvilOmens, data.EnchantmentZombieMastery,
	data.EnchantmentAuraOfMajesty, data.EnchantmentWindMastery, data.EnchantmentSuppressMagic,
	data.EnchantmentTimeStop, data.EnchantmentNatureAwareness, data.EnchantmentNaturesWrath,
	data.EnchantmentHerbMastery, data.EnchantmentChaosSurge, data.EnchantmentDoomMastery,
	data.EnchantmentGreatWasting, data.EnchantmentMeteorStorm, data.EnchantmentArmageddon,
	data.EnchantmentTranquility, data.EnchantmentLifeForce, data.EnchantmentCrusade,
	data.EnchantmentJustCause, data.EnchantmentHolyArms,
}

func (model *GameModel) reactToMaintainedMagic() {
	turn, difficulty := model.TurnNumber, int(model.Settings.Difficulty)
	// Exile suspends audiences but leaves contact and active globals
	// intact. Their diplomatic effects continue during Spell of Return.
	for _, caster := range model.Players {
		if caster.IsNeutral() || caster.Defeated {
			continue
		}
		for _, observer := range model.Players {
			if observer == caster || observer.IsNeutral() || observer.Defeated {
				continue
			}
			if caster.CastingSpell.IsSpellOfMastery() {
				observer.ReactToMastery(caster, true, turn, difficulty)
			}
			for _, e := range reactionOrder {
				if caster.HasEnchantment(e) {
					observer.ReactToGlobal(caster, e, true, turn, difficulty)
				}
			}
		}
	}
}

// Keep bookkeeping for unknown wizards separate from the discovery events.
func (model *GameModel) AdvanceDiplomacy() {
	model.advanceDiplomacy(nil)
}

func (model *GameModel) advanceDiplomacy(present func(GameEvent)) {
	turn, difficulty := model.TurnNumber, int(model.Settings.Difficulty)
	for i, p := range model.Players {
		for _, other := range model.Players[i+1:] {
			p.AdvanceTreatyWith(other, turn, difficulty)
		}
	}
	model.empireReactions()
	for i, p := range model.Players {
		for _, other := range model.Players[i+1:] {
			p.DriftWith(other, turn)
		}
	}
	offers := diplomacy.Negotiate(model, model.Players)
	if present == nil {
		model.deliverEnvoys(offers)
		return
	}
	for _, offer := range offers {
		present(&GameEventDiplomacy{Envoy: offer, Player: model.Players[0], Enemy: offer.Rival})
	}
	model.recoverInterest()
}

// When the caller collects prompts for later, monthly recovery still runs
// after the last answer, including changes to third parties' treaties.
func (model *GameModel) deliverEnvoys(offers []*diplomacy.Envoy) {
	pending := len(offers)
	if pending == 0 {
		model.recoverInterest()
		return
	}
	finish := func() {
		pending--
		if pending == 0 {
			model.recoverInterest()
		}
	}
	for _, offer := range offers {
		select {
		case model.Events <- &GameEventDiplomacy{Envoy: offer, Player: model.Players[0], Enemy: offer.Rival, afterAudience: finish}:
		default:
			finish()
		}
	}
}

func (model *GameModel) recoverInterest() {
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
		if other.IsNeutral() || other.Defeated {
			continue
		}
		army := other.LatestWizardPower().Army
		if army > 0 && army < strength && 1+dice.IntN(100) >= strength*50/army && dice.IntN(20) == 0 {
			other.ReactToIncident(human, dialogue.Message{Group: dialogue.Army}, -10, model.TurnNumber, int(model.GetDifficulty()))
		}
	}
	land := model.Settings.LandSize
	excess := len(human.Cities) - 3*(land+1)
	if model.TurnNumber%2 != 0 || excess <= 0 {
		return
	}
	for _, p := range model.Players {
		if p.IsNeutral() || p.Defeated || dice.IntN(4) != 0 {
			continue
		}
		penalty := 4 * ((excess / max(1, land+6-int(model.Settings.Difficulty))) * (1 + dice.IntN(4)) / 3)
		if p.IsAI() {
			penalty /= 2
		}
		for other, r := range p.PlayerRelations {
			if r.Treaty != data.TreatyAlliance {
				other.ReactToIncident(p, dialogue.Message{Group: dialogue.Expansion}, -min(15, penalty), model.TurnNumber, int(model.GetDifficulty()))
			}
		}
	}
}
