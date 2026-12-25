package ai

import (
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func (ai *Enemy2AI) ManageRealm(p *player.Player, world player.AIServices) {
	if world.GetAggressiveAI() {
		ai.aggressiveEconomy(p)
		return
	}
	turn := int(world.GetTurnNumber())
	// The first study starts during settlement, after income. Recover a
	// missing project in older campaigns with candidates already in hand.
	idle := p.ResearchingSpell.Invalid() && !p.MagicSuspended()
	if turn >= 2 && idle && len(p.ResearchCandidateSpells.Spells) > 0 {
		ChooseResearch(p, world)
	} else {
		reviewShares(p, turn, dice.IntN)
		if idle && len(p.ResearchCandidateSpells.Spells) == 0 {
			// Keep HD's existing allocation for an exhausted book.
			ChooseResearch(p, world)
		}
	}
	balanceReserves(p, turn, dice.IntN)
	reviewTaxes(p, turn, world, dice.IntN)
	ai.ManageProduction(p, world)
}

// ChooseResearch starts a new project immediately, including after a
// reward or trade. The wizard reassigns power before estimating study times.
func ChooseResearch(p *player.Player, world player.AIServices) {
	if len(p.ResearchCandidateSpells.Spells) > 0 {
		p.AIMagic.ReviewShares = 0
		reviewShares(p, int(world.GetTurnNumber()), dice.IntN)
	}
	chooseResearch(p, world.GetEnemies(p), world.ComputePower(p), dice.IntN)
}

// The computer uses the projected ledger. In particular, difficulty scales
// combined expenses here even though the actual debit uses individual wages.
func projectedIncome(p *player.Player) (gold, food int) {
	if p.HasEnchantment(data.EnchantmentTimeStop) {
		return 0, 0
	}
	economy := p.Economy()
	gold = player.GoldPerNoble*p.GetNobleHeroes() - economy.Upkeep(p.TotalUnitUpkeepGold())
	food = -economy.Upkeep(p.TotalUnitUpkeepFood())
	receipts := p.CityReceipts()
	for _, c := range p.Cities {
		if !c.Outpost {
			gold += receipts.Gold(c)
			food += max(0, receipts.SurplusFood(c))
		}
	}
	// Planning values the signed balance after army upkeep. Actual food
	// sales are floored at zero in the separate monthly collection pass.
	return gold + food/2, food
}

// The forecast for both army cuts and spell orders scales the whole
// mana expense after retorts. It does not change the monthly debit.
func projectedMana(p *player.Player, world player.AIServices) int {
	if p.HasEnchantment(data.EnchantmentTimeStop) {
		return -data.EnchantmentTimeStop.UpkeepMana()
	}
	expense := p.ManaUpkeep(p.TotalUnitUpkeepMana() + p.TotalEnchantmentUpkeep(world))
	return p.ManaFromPower(world.ComputePower(p)) - p.Economy().Upkeep(expense)
}

func reviewTaxes(p *player.Player, turn int, world player.AIServices, roll func(int) int) {
	gold, food := projectedIncome(p)
	step := p.TaxRate.Multiply(fraction.FromInt(2)).ToInt()
	if gold < (turn/50)*75 && step < 6 {
		step++
		// Both income checks use this month's opening receipts. Apply
		// only the final rate so a temporary hike cannot displace workers.
	}
	if gold > 200 && step > 1 {
		step--
	}
	rate := fraction.Make(min(4, step), 2)
	if !rate.Equals(p.TaxRate) {
		p.UpdateTaxRate(rate)
	}
	if food >= 0 {
		return
	}
	// Each try samples the entire city list. A failed draw consumes a try.
	towns := world.AllCities()
	for tries := 0; len(towns) > 0 && food < 0 && tries < 50; tries++ {
		c := towns[roll(len(towns))]
		if c.GetBanner() == p.GetBanner() && !c.Outpost && c.ConvertWorkerToFarmer() {
			food += 2
		}
	}
}

func balanceReserves(p *player.Player, turn int, roll func(int) int) {
	alchemy := p.Wizard.RetortEnabled(data.RetortAlchemy)
	if p.CastingSpell.Name == "Spell of Return" {
		// Original AI replaces its reserve during banishment. The separate
		// casting pass allows the computer to progress even at zero mana.
		p.Mana, p.Gold = p.Gold, 0
		if !alchemy {
			p.Mana /= 2
		}
		return
	}
	if alchemy {
		total := p.Gold + p.Mana
		if turn < 150 {
			p.Gold = min(player.ReserveLimit, total*9/10)
			p.Mana = min(player.ReserveLimit, total-p.Gold)
		} else {
			p.Mana = min(player.ReserveLimit, total*7/10)
			p.Gold = min(player.ReserveLimit, total-p.Mana)
		}
		return
	}
	if p.Mana == 0 {
		p.Gold, p.Mana = p.Gold/2, p.Gold/4
	}
	if roll(10) != 0 {
		return
	}
	switch {
	case p.Mana < p.Gold/5:
		if p.Gold > 100 {
			p.AddMana(p.Gold / 4)
			p.Gold -= p.Gold / 2
		}
	case p.Gold < p.Mana/4:
		if p.Mana > 100 {
			p.AddGold(p.Mana / 4)
			p.Mana -= p.Mana / 2
		}
	case turn < 100 && p.Mana > 50:
		p.AddGold(p.Mana / 4)
		p.Mana -= p.Mana / 2
	}
}

const (
	favorResearch = 1
	favorSkill    = 2
	favorSummons  = 3
	hostileMagic  = 4
	disruptWizard = 5
	favorMana     = 6
)

// Strategy compares upkeep after Fame and mana discounts, before the
// additional difficulty adjustment used on the economy report.
func strategicUpkeep(p *player.Player, world player.CityEnchantmentsProvider) int {
	mana := p.ManaUpkeep(p.TotalUnitUpkeepMana() + p.TotalEnchantmentUpkeep(world))
	return p.TotalUnitUpkeepGold() + 2*mana
}

func magicStrategy(p *player.Player, world player.AIServices) int {
	var human *player.Player
	atWar := false
	for _, other := range world.GetEnemies(p) {
		if other.IsNeutral() {
			continue
		}
		r, _ := p.GetDiplomaticRelation(other)
		if r != nil && r.Hostility >= player.HostilityWarlike {
			atWar = true
		}
		if other.IsHuman() {
			human = other
			// 1.31 checks the human's Mastery, but the rival's own spell
			// for the second test, using Cruel Unminding's base cost.
			if other.CastingSpell.IsSpellOfMastery() || (r != nil && r.Hostility >= player.HostilityAnnoyed && p.CastingSpell.CastCost >= 250) {
				for _, name := range []string{"Spell Blast", "Drain Power", "Cruel Unminding"} {
					if p.KnownSpells.FindByName(name).Valid() {
						return disruptWizard
					}
				}
			}
		}
	}
	if atWar {
		return hostileMagic
	}
	// The second DOS comparison tests 3/4 of this same count against
	// itself, so only the absolute threshold can select research.
	if len(p.KnownSpells.Spells) < 20 {
		return favorResearch
	}
	skill := p.ComputeCastingSkill()
	if skill < 20 || (human != nil && skill < human.ComputeCastingSkill()*3/2) {
		return favorSkill
	}
	if human != nil && strategicUpkeep(p, world) < strategicUpkeep(human, world) {
		return favorSummons
	}
	return 0
}

// ReviewMagicStrategy runs after hostility changes, before a completed spell
// clears the current order. The chosen strategy also affects the next order.
func ReviewMagicStrategy(p *player.Player, world player.AIServices, roll func(int) int) {
	plan := &p.AIMagic
	plan.ReviewStrategy--
	if plan.ReviewStrategy <= 0 {
		plan.ReviewStrategy = 16 + roll(10)
		plan.Strategy = magicStrategy(p, world)
	}
}

func reviewShares(p *player.Player, turn int, roll func(int) int) {
	plan := &p.AIMagic
	plan.ReviewShares--
	if plan.ReviewShares > 0 {
		return
	}
	plan.ReviewShares = 16 + roll(10)
	researchable := false
	for _, s := range p.ResearchPoolSpells.Spells {
		if s.Valid() && !p.KnownSpells.Contains(s) {
			researchable = true
			break
		}
	}
	skill, research := int(math.Round(p.PowerDistribution.Research*100))/2, 0
	if researchable {
		skill, research = 10, 10
		base := p.ComputeCastingSkill()
		const (
			manaShare = iota
			skillShare
			researchShare
		)
		for range 5 {
			choice := roll(3)
			switch p.Objective {
			case player.Theurgist:
				if roll(3) == 0 {
					choice = researchShare
				}
			case player.Militarist:
				if roll(3) == 0 {
					choice = skillShare
				}
			case player.Perfectionist:
				if roll(3) == 0 {
					choice = manaShare
				}
			}
			if base > 100 && roll(3) == 0 {
				choice = researchShare
			}
			if p.Wizard.RetortEnabled(data.RetortAlchemy) && roll(3) == 0 {
				choice = manaShare
			}
			switch plan.Strategy {
			case favorMana:
				if roll(3) == 0 {
					choice = manaShare
				}
			case favorResearch:
				if roll(3) == 0 {
					choice = researchShare
				}
			case favorSkill:
				if roll(3) == 0 {
					choice = skillShare
				}
			}
			if p.Mana < turn*3 && roll(2) == 0 {
				choice = manaShare
			}
			if p.Mana > 1000 {
				choice = skillShare
				if roll(2) == 0 {
					choice = researchShare
				}
			}
			if choice == skillShare && p.Mana*4 < base {
				choice = manaShare
			}
			switch choice {
			case skillShare:
				skill += 10
			case researchShare:
				research += 10
			}
		}
		// The research check really is spell 90, while the casting check is 213.
		if p.ResearchingSpell.Name == "Fire Elemental" {
			research, skill = 70, 10
		}
		if p.CastingSpell.IsSpellOfMastery() {
			research, skill = 0, 10
		}
		if turn < 30 {
			research, skill = 35, 25
		}
	}
	p.PowerDistribution = player.PowerDistribution{Mana: float64(100-skill-research) / 100, Research: float64(research) / 100, Skill: float64(skill) / 100}
}
