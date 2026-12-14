package ai

import (
	"cmp"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
)

// Continents are separate on each plane. An absent entry represents ocean.
type landBalance struct {
	own, opposing, assets int
}
type continents map[data.PlanePoint]*landBalance

func (c continents) at(x, y int, z data.Plane) *landBalance {
	return c[data.PlanePoint{X: x, Y: y, Plane: z}]
}
func (c continents) army(u units.StackUnit) *landBalance {
	return c.at(u.GetX(), u.GetY(), u.GetPlane())
}
func (b *landBalance) margin() int {
	diff := b.own - b.assets/10 - b.opposing
	if diff > 0 {
		return max(0, diff-25)
	}
	return diff
}

func militaryValue(u units.StackUnit) int {
	if u.IsTransport() || u.HasAbility(data.AbilityConstruction) || u.HasAbility(data.AbilityCreateOutpost) {
		return 0
	}
	return combat.FieldStrength(u)
}

func surveyLand(p *player.Player, w player.AIServices, magic data.MagicSetting) continents {
	out := continents{}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := w.GetMap(plane)
		if m == nil || m.Map == nil {
			continue
		}
		for _, land := range m.GetContinents() {
			b := new(landBalance)
			for _, pt := range land.Values() {
				out[data.PlanePoint{X: pt.X, Y: pt.Y, Plane: plane}] = b
			}
		}
		for _, pt := range m.GetEncounterLocations() {
			b := out.at(pt.X, pt.Y, plane)
			if b == nil || !p.IsExplored(pt.X, pt.Y, plane) {
				continue
			}
			for _, u := range m.GetEncounter(pt.X, pt.Y).Units {
				b.opposing += u.StrategicCost() / 10
			}
		}
	}
	for _, s := range p.Stacks {
		if s.IsEmpty() {
			continue
		}
		if b := out.at(s.X(), s.Y(), s.Plane()); b != nil {
			value := 0
			for _, u := range s.Units() {
				value += militaryValue(u)
			}
			b.own += value / 10
		}
	}
	for _, other := range w.GetEnemies(p) {
		if p.ProtectedFrom(other) {
			continue
		}
		for _, army := range other.Stacks {
			s := p.ObserveEnemy(army)
			if s == nil {
				continue
			}
			if b := out.at(s.X(), s.Y(), s.Plane()); b != nil {
				value := 0
				for _, u := range s.Units() {
					value += combat.FieldStrength(u)
				}
				b.opposing += value / 10
			}
		}
	}
	// In 1.31 the city pass assigns rather than accumulates. The latest
	// settlement sets the overhead, then the node pass adds to it.
	for _, town := range p.GetCities() {
		if b := out.at(town.X, town.Y, town.Plane); b != nil {
			b.assets = townValue(town, 2*int(w.GetTurnNumber()))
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

// Order reductions from a single projection. Treasury reserves do not
// postpone this decision. Changes to unrest affect the next projection.
func trimForces(p *player.Player, turn uint64, land continents, gold, food, mana int) []units.StackUnit {
	type candidate struct {
		unit  units.StackUnit
		value int
	}
	var regular, summoned []candidate
	roster := slices.Collect(p.Units())
	slices.SortStableFunc(roster, func(a, b units.StackUnit) int { return cmp.Compare(a.RecruitmentOrder(), b.RecruitmentOrder()) })
	if gold < 0 || food < 0 || mana < 0 {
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
	}
	var losses []units.StackUnit
	removed := make(map[units.StackUnit]bool)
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
			income += max(1, p.Economy().Upkeep(raw.UpkeepGold+raw.UpkeepMana))
			rations++
			losses = append(losses, x.unit)
			removed[x.unit] = true
		}
	}
	cut(regular, gold, food)
	cut(summoned, mana, 0)
	// Keep the oldest surviving specialist of each kind per landmass.
	settlers, builders := make(map[*landBalance]bool), make(map[*landBalance]bool)
	for _, u := range roster {
		b := land.army(u)
		if b == nil || removed[u] {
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
	expense := p.ManaUpkeep(p.TotalUnitUpkeepMana() + p.TotalEnchantmentUpkeep(w))
	mana := p.ManaFromPower(w.ComputePower(p)) - p.Economy().Upkeep(expense)
	if p.HasEnchantment(data.EnchantmentTimeStop) {
		mana = -data.EnchantmentTimeStop.UpkeepMana()
	}
	if gold >= 0 && food >= 0 && mana >= 0 && countSettlerPipeline(p) < 2 && (w.GetTurnNumber() <= 200 || countEngineers(p) < 2) {
		return nil
	}
	return trimForces(p, w.GetTurnNumber(), surveyLand(p, w, magic), gold, food, mana)
}
