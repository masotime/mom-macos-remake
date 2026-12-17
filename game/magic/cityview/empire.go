package cityview

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// EmpireEconomy supplies sources outside the player's own cities and armies.
type EmpireEconomy interface {
	player.CityEnchantmentsProvider
	PowerSources(*player.Player, func(name, origin string, value float64)) int
	ManaShortActive() bool
}

type EmpireResource int

const (
	EmpireGold EmpireResource = iota
	EmpireMana
	EmpireFood
	EmpirePower
	EmpireResearch
	EmpireSkill
	empireResourceCount
)

func (r EmpireResource) String() string {
	return [...]string{"Gold", "Mana", "Food", "Power", "Research", "Skill"}[r]
}

// An entry is a signed change, including rebates against costs and penalties
// against production. Power from nodes can be fractional before rounding.
type accountEntry struct {
	source, origin string
	change         float64
	expense        bool
	group          string
}

const (
	wagesGroup    = "Army upkeep"
	buildingGroup = "Building upkeep"
	tradeGroup    = "Trade buildings"
	unitGroup     = "Unit spells"
	cityGroup     = "City spells"
	globalGroup   = "Global spells"
)

type account struct {
	entries          []accountEntry
	income, expenses float64
	note             string
	casting          *castingSummary
}

// Capacity is a level. Only the training above it is earned per turn.
type castingSummary struct {
	wizard, fortress int
	archmage         bool
	heroes           []fortressCaster
}

type fortressCaster struct {
	name        string
	skill, help int
}

func (a *account) net() int { return int(math.Round(a.income - a.expenses)) }

func (a *account) add(name, origin string, change float64, expense bool, group string) {
	if change == 0 {
		return
	}
	a.entries = append(a.entries, accountEntry{name, origin, change, expense, group})
	if expense {
		a.expenses -= change
	} else {
		a.income += change
	}
}

func (a *account) earn(name, origin string, value int) {
	a.add(name, origin, float64(value), false, "")
}
func (a *account) pay(name, origin string, cost int) { a.add(name, origin, -float64(cost), true, "") }
func (a *account) upkeep(group, name, origin string, cost int) {
	a.add(name, origin, -float64(cost), true, group)
}

// Sort independently of map iteration. Itemization is lossless, even for
// identical units in the same stack. Only the summary combines occurrences.
func (a *account) rows(itemize bool) []accountEntry {
	rows := slices.Clone(a.entries)
	rows = groupEntries(rows, itemize)
	if itemize || len(rows) <= ledgerCapacity {
		return rows
	}
	// Keep named sources when they fit. For a large empire, show army
	// and building totals together without paging past individual units.
	distinct := make(map[string]int)
	for _, row := range rows {
		distinct[row.group]++
	}
	rows = slices.Clone(a.entries)
	for i, entry := range rows {
		if entry.group != "" && distinct[entry.group] > 1 {
			rows[i].source = entry.group
		}
	}
	return groupEntries(rows, false)
}

func groupEntries(rows []accountEntry, itemize bool) []accountEntry {
	slices.SortStableFunc(rows, func(l, r accountEntry) int {
		if l.expense != r.expense {
			if l.expense {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(l.source, r.source), cmp.Compare(l.origin, r.origin), cmp.Compare(l.change, r.change))
	})
	if itemize {
		return rows
	}
	summary := rows[:0]
	for len(rows) > 0 {
		entry := rows[0]
		n := 1
		for n < len(rows) && rows[n].source == entry.source && rows[n].expense == entry.expense {
			entry.change += rows[n].change
			n++
		}
		if n > 1 {
			switch entry.source {
			case wagesGroup:
				entry.origin = fmt.Sprintf("%d units", n)
			case buildingGroup, tradeGroup:
				entry.origin = fmt.Sprintf("%d buildings", n)
			case unitGroup, cityGroup, globalGroup:
				entry.origin = fmt.Sprintf("%d spells", n)
			default:
				if entry.origin == rows[n-1].origin {
					entry.origin = fmt.Sprintf("%s × %d", entry.origin, n)
				} else {
					entry.origin = fmt.Sprintf("%d entries", n)
				}
			}
		}
		summary = append(summary, entry)
		rows = rows[n:]
	}
	return summary
}

func unitOrigin(p *player.Player, u units.StackUnit) string {
	x, y, plane := u.GetX(), u.GetY(), u.GetPlane()
	if c := p.FindCity(x, y, plane); c != nil {
		return c.Name
	}
	return fmt.Sprintf("%s (%d, %d)", plane, x, y)
}

func (a *account) gold(p *player.Player) {
	for _, c := range p.Cities {
		for _, r := range goldSources(c, true) {
			switch r.building {
			case building.BuildingMarketplace, building.BuildingBank, building.BuildingMerchantsGuild:
				a.add(r.Name, c.Name, float64(r.Count), false, tradeGroup)
			default:
				a.earn(r.Name, c.Name, r.Count)
			}
		}
		for _, r := range buildingCosts(c) {
			a.upkeep(buildingGroup, "Building · "+r.Name, c.Name, r.Count)
		}
	}
	for _, h := range p.Heroes {
		if h != nil && h.Status == herolib.StatusEmployed && h.HasAbility(data.AbilityNoble) {
			a.earn("Noble", h.GetName(), player.GoldPerNoble)
		}
	}
	food := p.FoodPerTurn()
	if food > 0 {
		a.earn("Surplus food", fmt.Sprintf("%d food", food), player.GoldFromFood(food))
	}
	wages := 0
	for u := range p.Units() {
		cost := u.GetUpkeepGold()
		wages += cost
		a.upkeep(wagesGroup, "Army · "+u.GetName(), unitOrigin(p, u), cost)
	}
	fame := p.GetFame()
	discount := min(wages, fame)
	a.pay("Fame discount", fmt.Sprintf("%d fame", fame), -discount)
	a.note = goldNote(wages, discount, food)
}

func goldNote(wages, discount, food int) string {
	return fmt.Sprintf("Army pay %d − %d from Fame = %d GP   ·   Food %+d = %d GP", wages, discount, wages-discount, food, player.GoldFromFood(food))
}

func foodConversion(food int) string {
	return fmt.Sprintf("Food after upkeep   %+d     ·     Gold from food   %+d     ·     2 food per gold", food, player.GoldFromFood(food))
}

func (a *account) food(p *player.Player) {
	for _, c := range p.Cities {
		for _, r := range foodSources(c, true) {
			a.earn(r.Name, c.Name, r.Count)
		}
		a.pay("Citizens", c.Name, c.RequiredFood())
		if deficit := -c.SurplusFood(); deficit > 0 {
			a.pay("Unfed citizens", c.Name, -deficit)
		}
	}
	for u := range p.Units() {
		a.upkeep(wagesGroup, "Army · "+u.GetName(), unitOrigin(p, u), u.GetUpkeepFood())
	}
	a.note = foodConversion(a.net())
}

func (a *account) mana(p *player.Player, world EmpireEconomy) {
	power := world.PowerSources(p, nil)
	allocated, _, _ := p.PowerDistribution.Allocate(power)
	a.earn("Power allocation", fmt.Sprintf("%.1f%% of %d power", p.PowerDistribution.Mana*100, power), allocated)
	a.earn("Mana Focusing", "25% of allocated mana, rounded down", p.ManaFromPower(power)-allocated)
	for u := range p.Units() {
		cost := p.UnitManaUpkeep(u)
		origin := unitOrigin(p, u)
		if cost < u.GetUpkeepMana() {
			origin += fmt.Sprintf(" · Conjurer saves %d", u.GetUpkeepMana()-cost)
		}
		a.upkeep(wagesGroup, "Army · "+u.GetName(), origin, cost)
		for _, spell := range u.GetUpkeepEnchantments() {
			a.upkeep(unitGroup, "Unit · "+spell.Name(), u.GetName()+" · "+unitOrigin(p, u), spell.UpkeepMana())
		}
	}
	for _, spell := range world.GetCityEnchantmentsByBanner(p.GetBanner()) {
		enchantment := spell.Enchantment.Enchantment
		a.upkeep(cityGroup, "City · "+enchantment.Name(), spell.City.Name, enchantment.UpkeepMana())
	}
	for _, spell := range p.GlobalEnchantments.Values() {
		a.upkeep(globalGroup, spell.String(), "Global enchantment", spell.UpkeepMana())
	}
	upkeep := int(a.expenses)
	a.pay("Channeler discount", "Half the combined upkeep", p.ManaUpkeep(upkeep)-upkeep)
	a.note = fmt.Sprintf("%.1f%% of %d power goes to mana. Open Power to see its sources.", p.PowerDistribution.Mana*100, power)
	if world.ManaShortActive() {
		a.note = "Mana Short halts power generation. Upkeep still applies."
	}
	if spell := p.CastingSpell; spell.Valid() {
		left := p.RemainingSpellCost()
		next := p.SkillAfterTraining(p.CastingSkillPerTurn(power))
		cost, _ := player.CastingPayment(left, min(32767, p.Mana+a.net()), p.RemainingCastingSkill, p.FortressSkill(), next)
		a.note = fmt.Sprintf("%s   ·   %d MP remaining   ·   Up to %d MP next turn after upkeep", spell.Name, left, cost)
	}
}

func (a *account) power(p *player.Player, world EmpireEconomy) {
	total := world.PowerSources(p, func(name, origin string, amount float64) {
		a.add(name, origin, amount, amount < 0, "")
	})
	raw := a.income - a.expenses
	if raw < 0 {
		a.add("Minimum power", "Cannot fall below zero", -raw, true, "")
	} else if raw > float64(total) {
		a.add("Rounding", "Whole power only", float64(total)-raw, false, "")
	}
	mana, research, skill := p.PowerDistribution.Allocate(total)
	a.note = fmt.Sprintf("Allocated before bonuses     ·     Mana %d     ·     Research %d     ·     Skill %d", mana, research, skill)
	if world.ManaShortActive() {
		a.note = "Mana Short halts power generation."
	}
}

func (a *account) research(p *player.Player, power int) {
	_, allocated, _ := p.PowerDistribution.Allocate(power)
	a.earn("Power allocation", fmt.Sprintf("%.1f%% of %d power", p.PowerDistribution.Research*100, power), allocated)
	for _, c := range p.Cities {
		if c.Outpost {
			continue
		}
		raw := 0
		for _, b := range c.Buildings.Values() {
			points := c.BuildingInfo.ResearchProduction(b)
			raw += points
			a.earn(c.BuildingInfo.Name(b), c.Name, points)
		}
		a.earn("Difficulty", c.Name, c.ResearchProduction()-raw)
	}
	for _, h := range p.Heroes {
		if h != nil && h.Status == herolib.StatusEmployed {
			a.earn("Sage", h.GetName(), h.GetAbilityResearch())
		}
	}
	base := int(p.SpellResearchPerTurn(power))
	a.earn("Minimum research", "Cannot fall below zero", base-a.net())
	spell := p.ResearchingSpell
	if !spell.Valid() {
		a.note = "Choose a spell to apply its research bonuses."
		return
	}
	bonus := spellbook.ResearchModifiers(&p.Wizard, spell, func(name string, percent int) {
		a.add(name, fmt.Sprintf("+%d%% of %d RP", percent, base), float64(base*percent)/100, false, "")
	})
	a.add("Rounding", "Whole points only", -float64(base*bonus%100)/100, false, "")
	a.note = fmt.Sprintf("%s     ·     %d base RP     ·     +%d%% before rounding", spell.DisplayName(), base, bonus)
}

func (a *account) skill(p *player.Player, power int) {
	_, _, allocated := p.PowerDistribution.Allocate(power)
	total := p.CastingSkillPerTurn(power)
	a.earn("Power allocation", fmt.Sprintf("%.1f%% of %d power", p.PowerDistribution.Skill*100, power), allocated)
	a.earn("Archmage", "+50%, rounded down", total-allocated)
	c := &castingSummary{wizard: p.ComputeCastingSkill(), archmage: p.Wizard.RetortEnabled(data.RetortArchmage)}
	c.fortress = p.FortressSkillSources(func(name string, skill, help int) {
		c.heroes = append(c.heroes, fortressCaster{name, skill, help})
	})
	a.casting = c
	after := p.SkillAfterTraining(total)
	a.note = fmt.Sprintf("Skill left %d   ·   After training %d", p.RemainingCastingSkill, after)
	if c.fortress != 0 {
		a.note += fmt.Sprintf("   ·   With the same heroes %d", after+c.fortress)
	}
}

// Freeze one report on open. Reopen after a workforce, spell or army change
// to recompute from the same sources as the city reports and the turn engine.
func empireAccount(p *player.Player, world EmpireEconomy, kind EmpireResource) account {
	var a account
	if kind >= EmpirePower && p.MagicSuspended() {
		a.note = "Power, research and training pause during Time Stop and banishment."
		return a
	}
	if p.HasEnchantment(data.EnchantmentTimeStop) {
		a.note = "Time Stop suspends normal income and upkeep."
		if kind == EmpireMana {
			fee := data.EnchantmentTimeStop.UpkeepMana()
			a.pay("Time Stop", "Global enchantment", fee)
			if p.Mana < fee {
				a.note = "Time Stop will end unless you have enough mana to pay its upkeep."
			}
		}
		return a
	}
	switch kind {
	case EmpireGold:
		a.gold(p)
	case EmpireFood:
		a.food(p)
	case EmpireMana:
		a.mana(p, world)
	case EmpirePower:
		a.power(p, world)
	case EmpireResearch:
		a.research(p, world.PowerSources(p, nil))
	case EmpireSkill:
		a.skill(p, world.PowerSources(p, nil))
	}
	return a
}
