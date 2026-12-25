package maplib

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/set"
)

// TreasurePlan is the part of a hoard fixed at world creation. The identities
// of a spell, prisoner, item, or special also depend on the eventual victor.
type TreasurePlan struct {
	Gold, Mana int
	Items      []int
	Prisoner   bool
	SpellRank  int // 1 through 4, or zero when absent
	Picks      int
}

// randomLair is an instruction for world generation, never a stored site.
const randomLair EncounterType = -1

func makeEncounter(site EncounterType, difficulty data.DifficultySetting, weak bool, plane data.Plane) *ExtraEncounter {
	var budget int
	switch {
	case site == EncounterTypePlaneTower:
		budget = 700 + 50*dice.IntN(11)
		plane = data.PlaneArcanus
	case weak && plane == data.PlaneMyrror:
		budget = 10 + 10*dice.IntN(20)
	case weak:
		budget = 10 + 10*dice.IntN(10)
	case plane == data.PlaneMyrror:
		budget = 200 + 100*dice.IntN(24)
	default:
		budget = 100 + 50*dice.IntN(29)
	}
	// The same die stream funds the site before choosing its kind.
	if site == randomLair {
		site = randomEncounterType()
	}
	e := populateEncounter(site, difficulty, plane, budget, dice.IntN)
	e.weak = weak
	return e
}

func guardRealm(site EncounterType, roll func(int) int) data.MagicType {
	switch site {
	case EncounterTypeSorceryNode:
		return data.SorceryMagic
	case EncounterTypeNatureNode:
		return data.NatureMagic
	case EncounterTypeChaosNode:
		return data.ChaosMagic
	case EncounterTypePlaneTower:
		return [...]data.MagicType{data.DeathMagic, data.DeathMagic, data.ChaosMagic, data.LifeMagic, data.NatureMagic, data.SorceryMagic}[roll(6)]
	case EncounterTypeAncientTemple, EncounterTypeRuins, EncounterTypeFallenTemple:
		if roll(4) == 3 {
			return data.LifeMagic
		}
		return data.DeathMagic
	default:
		return [...]data.MagicType{data.DeathMagic, data.DeathMagic, data.ChaosMagic, data.ChaosMagic, data.NatureMagic}[roll(5)]
	}
}

func pickGuard(candidates []units.Unit, budget, divisors int, exclude units.Unit, roll func(int) int) units.Unit {
	// The last roll counts against the limit even if it finds a unit.
	// Keep spending rolls on a failed search so the next hoard starts
	// on the right face, without rescanning an unaffordable roster.
	const attempts = 200
	for try := 1; try <= attempts; try++ {
		limit := budget / (1 + roll(divisors))
		best := units.UnitNone
		cost := 0
		for i := range candidates {
			u := &candidates[i]
			// Only the fantastic roster is searched. Torin has a Life
			// realm for combat but occupies a hero slot.
			if u.Race != data.RaceFantastic || u.HasAbility(data.AbilityTransport) || u.Equals(exclude) {
				continue
			}
			if v := u.StrategicCost(); v > cost && v < limit {
				best, cost = *u, v
			}
		}
		if try == attempts {
			break
		}
		if !best.IsNone() {
			return best
		}
		if limit == budget {
			for range attempts - try {
				roll(divisors)
			}
			break
		}
	}
	return units.UnitNone
}

func populateEncounter(site EncounterType, difficulty data.DifficultySetting, plane data.Plane, budget int, roll func(int) int) *ExtraEncounter {
	e := &ExtraEncounter{Type: site, ExploredBy: set.MakeSet[Wizard]()}
	// Extreme is an extra setting between Hard and Impossible in this engine.
	factor := int(difficulty) + 1
	if difficulty == data.DifficultyImpossible {
		factor = 5
	}
	budget = budget * factor / 4
	candidates := units.UnitsByRealm(guardRealm(site, roll))
	primary := pickGuard(candidates, budget, 4, units.UnitNone, roll)
	if !primary.IsNone() {
		n := budget / primary.StrategicCost()
		if n > 1 && roll(2) == 0 {
			n--
		}
		n = min(n, 8)
		for range n {
			e.Units = append(e.Units, primary)
		}
		e.Budget = n * primary.StrategicCost()
		left := budget - e.Budget
		secondary := pickGuard(candidates, left, 10-n, primary, roll)
		if !secondary.IsNone() {
			count := min(9-n, left/secondary.StrategicCost())
			for range count {
				e.Units = append(e.Units, secondary)
			}
			e.Budget += count * secondary.StrategicCost() / 2
		}
	}
	if difficulty != data.DifficultyImpossible {
		e.Budget = e.Budget * 4 / factor
	}
	percent := 0
	if plane == data.PlaneMyrror {
		percent = 76 + roll(100)
	} else {
		percent = 50 + roll(76)
	}
	e.Budget = max(50, e.Budget*percent/100)
	e.Treasure = rollTreasure(site, e.Budget, roll)
	return e
}

// RollLegacyTreasure covers encounters from saves made before plans were stored.
func (e *ExtraEncounter) RollLegacyTreasure() *TreasurePlan {
	if e.Treasure == nil {
		e.Treasure = rollTreasure(e.Type, max(e.Budget, 50), dice.IntN)
	}
	return e.Treasure
}

func rollTreasure(site EncounterType, budget int, roll func(int) int) *TreasurePlan {
	p := &TreasurePlan{}
	if site == EncounterTypePlaneTower {
		p.SpellRank = 1 + roll(4)
		budget += 100 - 50*p.SpellRank*p.SpellRank
	}
	for budget >= 50 {
		// The first two faces of the 15-sided die are more frequent.
		// Rejected purchases reroll this die without spending treasure.
		switch roll(15) {
		case 0, 1:
			p.Gold += min(1+roll(20), budget/10) * 10
			budget -= 200
		case 2, 3:
			p.Mana += min(1+roll(20), budget/10) * 10
			budget -= 200
		case 4, 5, 6, 7, 8:
			if budget >= 300 && len(p.Items) < 3 {
				price := min(400+100*roll(27), budget/10*10)
				p.Items = append(p.Items, price)
				budget -= price
			}
		case 9:
			if budget >= 400 && !p.Prisoner {
				p.Prisoner = true
				budget -= 1000
			}
		case 10, 11, 12:
			rank := 1 + roll(4)
			cost := 50 * rank * rank
			if cost <= budget && p.SpellRank < 4 && p.Picks == 0 {
				p.SpellRank = min(4, p.SpellRank+rank)
				budget -= cost
			}
		case 13, 14:
			roll(4) // Both branches award two picks at 3,000 or more.
			if budget >= 1000 {
				p.Picks = min(2, budget/1000)
				budget -= 3000
			}
		}
	}
	if p.Picks != 0 {
		return &TreasurePlan{Picks: p.Picks}
	}
	return p
}

// Both tower entrances start with identical guards and rewards. Each side
// retains its own exploration history and survivors after an unsuccessful raid.
func MatchTowers(arcanus, myrror *Map) {
	for _, pt := range arcanus.GetEncounterLocations() {
		e := arcanus.GetEncounter(pt.X, pt.Y)
		if e != nil && e.Type == EncounterTypePlaneTower {
			if twin := myrror.GetEncounter(pt.X, pt.Y); twin != nil && twin.Type == e.Type {
				twin.Budget, twin.Treasure = e.Budget, e.Treasure
				twin.Units = append([]units.Unit(nil), e.Units...)
			}
		}
	}
}

// Scout records the scouting prompt separately from fighting the guards.
// Declining to enter cannot erase the result of an earlier battle.
func (e *ExtraEncounter) Scout(w Wizard, fought bool) {
	if e.ExploredBy == nil {
		e.ExploredBy = set.MakeSet[Wizard]()
	}
	e.ExploredBy.Insert(w)
	if fought {
		if e.FoughtBy == nil {
			e.FoughtBy = set.MakeSet[Wizard]()
		}
		e.FoughtBy.Insert(w)
	}
}

// GuardReport follows the Surveyor's two knowledge flags, listing only
// surviving types. The entry dialog always names just the first guard.
func (e *ExtraEncounter) GuardReport(w Wizard) []string {
	if e.ExploredBy == nil || !e.ExploredBy.Contains(w) {
		return []string{"Unexplored"}
	}
	if len(e.Units) == 0 {
		return []string{"Empty"}
	}
	first := e.Units[0]
	if e.FoughtBy != nil && e.FoughtBy.Contains(w) {
		for _, u := range e.Units[1:] {
			if !first.Equals(u) {
				return []string{first.DisplayName(), u.DisplayName()}
			}
		}
	}
	return []string{first.DisplayName()}
}
