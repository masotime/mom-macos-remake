package ai

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Continents are separate on each plane. An absent entry represents ocean.
type landBalance struct {
	own, opposing, assets        int
	ownCost, foreignCost         int
	index, size                  int
	settled, hasTargets, staging bool
}
type continents map[data.PlanePoint]*landBalance

func (c continents) at(x, y int, z data.Plane) *landBalance {
	return c[data.PlanePoint{X: x, Y: y, Plane: z}]
}
func (c continents) army(u units.StackUnit) *landBalance {
	return c.at(u.GetX(), u.GetY(), u.GetPlane())
}
func (b *landBalance) dominant() bool {
	return b.ownCost > 10*b.foreignCost
}

// A spirit sees the initial rating of its own and later islands. Only
// earlier ones have been through target selection. Sea groups go last.
func (b *landBalance) openToSpirits(from *landBalance) bool {
	if b == nil {
		return false
	}
	if b.settled && b.dominant() {
		return true
	}
	return (from == nil || b.index < from.index) && (!b.hasTargets || b.staging)
}

func (b *landBalance) margin() int {
	diff := b.own - b.assets/10 - b.opposing
	if diff > 0 {
		return max(0, diff-25)
	}
	return diff
}

// Both blessing priority and projected savings use the unit type table.
// Noble waives actual wages only. Its heroes store zero in UpkeepGold.
func baseArmyUpkeep(raw units.Unit) int {
	if raw.Race == data.RaceHero {
		return (raw.StrategicCost() + 49) / 50
	}
	return raw.UpkeepGold + raw.UpkeepMana
}

func militaryValue(u units.StackUnit) int {
	if u.IsTransport() || u.HasAbility(data.AbilityConstruction) || u.HasAbility(data.AbilityCreateOutpost) {
		return 0
	}
	return combat.FieldStrength(u)
}

func orderByRecruitment(roster []units.StackUnit) {
	slices.SortStableFunc(roster, func(a, b units.StackUnit) int { return cmp.Compare(a.RecruitmentOrder(), b.RecruitmentOrder()) })
}

// The first unit opens the square's record. Later units below the
// Barbarian Swordsmen index take a one-third reduction, even Catapults
// and Barbarian Spearmen. Transports already contribute zero.
func ownStrength(roster []units.StackUnit) int {
	total := 0
	for i, u := range roster {
		n := militaryValue(u)
		id := u.GetRawUnit().GetId()
		if i > 0 && (u.IsHero() || id == units.Catapult.GetId() || id == units.BarbarianSpearmen.GetId()) {
			n = 2 * n / 3
		}
		total += n
	}
	return total
}

type squareArmy struct {
	at     data.PlanePoint
	troops []units.StackUnit
}

// Orders can split one army between several Go stacks. Classic scans
// troop records in order and makes one entry per square, on each plane.
func ownArmies(p *player.Player) []squareArmy {
	return groupArmies(slices.Collect(p.Units()))
}

// Sort a private list so that splitting orders does not change tied scores.
func groupArmies(roster []units.StackUnit) []squareArmy {
	return armyTable(roster, 0, nil)
}

func armyTable(roster []units.StackUnit, limit int, skip func(data.PlanePoint) bool) []squareArmy {
	orderByRecruitment(roster)
	index := make(map[data.PlanePoint]int)
	var armies []squareArmy
	for _, u := range roster {
		pt := data.PlanePoint{X: u.GetX(), Y: u.GetY(), Plane: u.GetPlane()}
		i, ok := index[pt]
		if !ok {
			if skip != nil && skip(pt) {
				continue
			}
			i = len(armies)
			index[pt] = i
			armies = append(armies, squareArmy{at: pt})
		}
		armies[i].troops = append(armies[i].troops, u)
		if len(armies) == limit {
			break
		}
	}
	return armies
}

func indexContinents(w player.AIServices) continents {
	out := continents{}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := w.GetMap(plane)
		if m == nil || m.Map == nil {
			continue
		}
		for index, land := range m.GetContinents() {
			b := &landBalance{index: index, size: land.Size()}
			for _, pt := range land.Values() {
				out[data.PlanePoint{X: pt.X, Y: pt.Y, Plane: plane}] = b
			}
		}
	}
	return out
}

func surveyLand(p *player.Player, w player.AIServices, magic data.MagicSetting) continents {
	out := indexContinents(w)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := w.GetMap(plane)
		if m == nil || m.Map == nil {
			continue
		}
		for _, pt := range m.GetEncounterLocations() {
			b := out.at(pt.X, pt.Y, plane)
			if b == nil || !p.IsExplored(pt.X, pt.Y, plane) {
				continue
			}
			// The landmass survey uses monster cost. The decision to
			// enter a lair separately estimates each guard in combat.
			for _, guard := range m.GetEncounter(pt.X, pt.Y).Units {
				b.opposing += guard.StrategicCost() / 10
			}
		}
	}
	out.countArmies(p, w.GetEnemies(p))
	// Sum friendly settlements and nodes before dividing by ten in margin.
	for _, town := range p.Cities {
		if b := out[town.GetPlanePoint()]; b != nil {
			b.settled = true
			b.assets += townValue(town, 2*int(w.GetTurnNumber()))
		}
	}
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if m := w.GetMap(z); m != nil {
			for _, pt := range m.GetMagicNodeLocations() {
				if b := out.at(pt.X, pt.Y, z); b != nil {
					if n := m.GetMagicNode(pt.X, pt.Y); n.MeldingWizard == p {
						b.assets += len(n.Zone) * (int(magic) + 1) * 2
					}
				}
			}
		}
	}
	return out
}

// Landmass control uses the cost of the types, separately from the
// tactical threat total. Settlers alone are omitted. A visible city
// garrison, engineer or peaceful neighbor still counts here.
func landmassCost(troops []units.StackUnit) int {
	total := 0
	for _, u := range troops {
		raw := u.GetRawUnit()
		if !raw.IsSettlers() {
			total += raw.StrategicCost()
		}
	}
	return total
}

func (land continents) countArmies(p *player.Player, rivals []*player.Player) {
	for _, a := range ownArmies(p) {
		if b := land[a.at]; b != nil {
			b.own += ownStrength(a.troops) / 10
			b.ownCost += landmassCost(a.troops)
		}
	}
	// Enemy town garrisons are accounted for separately in 1.31.
	// Combine visible field groups before truncating to tenths.
	values := make(map[data.PlanePoint]int)
	for _, other := range rivals {
		protected := p.ProtectedFrom(other)
		for s, z := range p.ObservedPositions(other) {
			pt := data.PlanePoint{X: s.X(), Y: s.Y(), Plane: z}
			b := land[pt]
			if b == nil {
				continue
			}
			if z == s.Plane() {
				b.foreignCost += landmassCost(s.Units())
			}
			if protected || other.FindCity(pt.X, pt.Y, z) != nil {
				continue
			}
			for _, u := range s.Units() {
				values[pt] += militaryValue(u)
			}
		}
	}
	for pt, n := range values {
		land[pt].opposing += n / 10
	}
}

// Order reductions from a single projection. Treasury reserves do not
// postpone this decision. Changes to unrest affect the next projection.
func trimForces(p *player.Player, land continents, gold, food, mana int) []units.StackUnit {
	type candidate struct {
		unit  units.StackUnit
		value int
	}
	var regular, summoned []candidate
	roster := slices.Collect(p.Units())
	orderByRecruitment(roster)
	for _, u := range roster {
		b := land.army(u)
		if b == nil {
			continue
		}
		value := combat.FieldStrength(u) / 10
		if b.margin() == 0 {
			value *= 2
		}
		if value >= 10000 {
			continue
		}
		if u.GetRawUnit().Race == data.RaceFantastic {
			summoned = append(summoned, candidate{u, value})
		} else {
			regular = append(regular, candidate{u, value})
		}
	}
	var losses []units.StackUnit
	cut := func(group []candidate, income int, rations int) {
		if income >= 0 && rations >= 0 {
			return
		}
		slices.SortStableFunc(group, func(a, b candidate) int { return cmp.Compare(a.value, b.value) })
		for i, x := range group {
			if i >= 200 || income >= 0 && rations >= 0 {
				break
			}
			raw := x.unit.GetRawUnit()
			income += max(1, p.Economy().Upkeep(baseArmyUpkeep(raw)))
			rations++
			losses = append(losses, x.unit)
		}
	}
	cut(regular, gold, food)
	cut(summoned, mana, 0)
	return losses
}

// Keep the oldest surviving specialist of each kind per landmass.
func trimSpecialists(p *player.Player, turn uint64, land continents) []units.StackUnit {
	var losses []units.StackUnit
	roster := slices.Collect(p.Units())
	orderByRecruitment(roster)
	settlers, builders := make(map[*landBalance]bool), make(map[*landBalance]bool)
	for _, u := range roster {
		b := land.army(u)
		if b == nil {
			continue
		}
		var seen map[*landBalance]bool
		switch {
		case u.HasAbility(data.AbilityCreateOutpost):
			seen = settlers
		case turn > 200 && u.HasAbility(data.AbilityConstruction):
			seen = builders
		default:
			continue
		}
		if seen[b] {
			losses = append(losses, u)
		}
		seen[b] = true
	}
	return losses
}

func ReviewForces(p *player.Player, w player.AIServices, magic data.MagicSetting) []units.StackUnit {
	if p.IsHuman() || p.IsNeutral() || w.GetAggressiveAI() || p.UnitCount() == 0 {
		return nil
	}
	gold, food := projectedIncome(p)
	mana := projectedMana(p, w)
	if gold >= 0 && food >= 0 && mana >= 0 {
		return nil
	}
	return trimForces(p, surveyLand(p, w, magic), gold, food, mana)
}

// ReviewSpecialists checks their locations after plane shifts and before marching.
func ReviewSpecialists(p *player.Player, w player.AIServices) []units.StackUnit {
	if p.IsHuman() || p.IsNeutral() || w.GetAggressiveAI() || p.UnitCount() < 2 {
		return nil
	}
	if countSettlerPipeline(p) < 2 && (w.GetTurnNumber() <= 200 || countEngineers(p) < 2) {
		return nil
	}
	return trimSpecialists(p, w.GetTurnNumber(), indexContinents(w))
}
