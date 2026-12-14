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
	others := world.GetEnemies(p)
	pickResearch := p.ResearchingSpell.Invalid() && !p.MagicSuspended()
	if pickResearch && len(p.ResearchCandidateSpells.Spells) > 0 {
		p.AIMagic.ReviewShares = 0
	}
	reviewMagic(p, turn, others, dice.IntN)
	if pickResearch {
		chooseResearch(p, others, world.ComputePower(p), dice.IntN)
	}
	balanceReserves(p, turn, dice.IntN)
	reviewTaxes(p, turn, world, dice.IntN)
	ai.ManageProduction(p, world)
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
	for _, c := range p.Cities {
		if !c.Outpost {
			gold += c.GoldSurplus()
			food += c.SurplusFood()
		}
	}
	return gold + player.GoldFromFood(food), food
}

func reviewTaxes(p *player.Player, turn int, world player.AIServices, roll func(int) int) {
	gold, food := projectedIncome(p)
	step := p.TaxRate.Multiply(fraction.FromInt(2)).ToInt()
	if gold < (turn/50)*75 && step < 6 {
		step++
		p.UpdateTaxRate(fraction.Make(step, 2))
		gold, food = projectedIncome(p)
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
			p.Mana += p.Gold / 4
			p.Gold -= p.Gold / 2
		}
	case p.Gold < p.Mana/4:
		if p.Mana > 100 {
			p.Gold += p.Mana / 4
			p.Mana -= p.Mana / 2
		}
	case turn < 100 && p.Mana > 50:
		p.Gold += p.Mana / 4
		p.Mana -= p.Mana / 2
	}
}

const (
	favorResearch = 1
	favorSkill    = 2
	hostileMagic  = 4
	disruptWizard = 5
	favorMana     = 6
)

func magicStrategy(p *player.Player, others []*player.Player) int {
	// The two "behind on spells" branches in 1.31 both set true.
	// This overwrites the earlier skill and troop assessments.
	strategy := favorResearch
	counter := p.KnownSpells.FindByName("Spell Blast").Valid() || p.KnownSpells.FindByName("Drain Power").Valid() || p.KnownSpells.FindByName("Cruel Unminding").Valid()
	for _, other := range others {
		r, _ := p.GetDiplomaticRelation(other)
		if r != nil && r.Hostility >= player.HostilityWarlike {
			strategy = hostileMagic
		}
		if counter && other.IsHuman() && (other.CastingSpell.IsSpellOfMastery() || (r != nil && r.Hostility == player.HostilityAnnoyed && p.CastingSpell.CastCost >= 250)) {
			return disruptWizard
		}
	}
	return strategy
}

func reviewMagic(p *player.Player, turn int, others []*player.Player, roll func(int) int) {
	plan := &p.AIMagic
	plan.ReviewStrategy--
	if plan.ReviewStrategy <= 0 {
		plan.ReviewStrategy = 16 + roll(10)
		plan.Strategy = magicStrategy(p, others)
	}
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
