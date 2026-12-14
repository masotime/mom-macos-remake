package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func (g *Game) resolveTown(yield coroutine.YieldFunc, attacker *player.Player, stack *player.UnitStack, defender *player.Player, town *city.City) cityResult {
	result := cityCaptured
	switch {
	case attacker.IsNeutral() && !stack.IsEmpty() && stack.Units()[0].GetRace() == data.RaceFantastic:
		result = g.Model.monsterVictory(stack, defender, town, dice.IntN)
	case town.Outpost:
		result = cityRazed
	case attacker.IsHuman():
		if g.confirmRazeTown(yield, town) {
			result = cityRazed
		}
	case !attacker.IsNeutral() && g.Model.computerRazes(attacker, defender, stack, town):
		result = cityRazed
	}
	g.takeCity(attacker, defender, town, result)
	return result
}

// A successful monster army disappears, including on a pillage. Raiders
// are normal units and instead become a neutral garrison.
func removeRampage(p *player.Player, stack *player.UnitStack) {
	for _, u := range stack.Units() {
		p.RemoveUnit(u)
	}
}

func (m *GameModel) roomForRuins() bool {
	// The two entrances of a tower share one lair record.
	count := 0
	for _, world := range []*maplib.Map{m.ArcanusMap, m.MyrrorMap} {
		if world == nil {
			continue
		}
		for _, pt := range world.GetEncounterLocations() {
			if world.Plane == data.PlaneMyrror && world.GetEncounter(pt.X, pt.Y).Type == maplib.EncounterTypePlaneTower && m.ArcanusMap != nil {
				if other := m.ArcanusMap.GetEncounter(pt.X, pt.Y); other != nil && other.Type == maplib.EncounterTypePlaneTower {
					continue
				}
			}
			count++
		}
	}
	return count < 102
}

// Rampage_Combat_City keeps the two most expensive surviving types,
// including every surviving copy. Ties for first go to the second type.
func ruinsGuards(stack *player.UnitStack) []units.Unit {
	var first, second units.Unit
	a, b := 0, 0
	for _, survivor := range stack.Units() {
		if survivor.GetHealth() <= 0 {
			continue
		}
		u := survivor.GetRawUnit()
		switch {
		case a != 0 && u.Equals(first):
			a++
		case b != 0 && u.Equals(second):
			b++
		case a == 0 || u.StrategicCost() > first.StrategicCost() || (b == 0 && u.StrategicCost() == first.StrategicCost()):
			second, b = first, a
			first, a = u, 1
		case b == 0 || u.StrategicCost() > second.StrategicCost():
			second, b = u, 1
		}
	}
	guards := make([]units.Unit, 0, a+b)
	for range a {
		guards = append(guards, first)
	}
	for range b {
		guards = append(guards, second)
	}
	return guards
}

func (m *GameModel) monsterVictory(stack *player.UnitStack, defender *player.Player, town *city.City, roll func(int) int) cityResult {
	if town.HasFortress() {
		return cityPillaged
	}
	if roll(2) == 0 || !m.roomForRuins() {
		if town.Outpost {
			return cityRuins
		}
		return cityPillaged
	}
	world := m.GetMap(town.Plane)
	pt := image.Pt(town.X, town.Y)
	if world.ExtraMap[pt] == nil {
		world.ExtraMap[pt] = make(map[maplib.ExtraKind]maplib.ExtraTile)
	}
	world.ExtraMap[pt][maplib.ExtraKindEncounter] = &maplib.ExtraEncounter{
		Type: maplib.EncounterTypeRuins, Units: ruinsGuards(stack),
		Treasure: &maplib.TreasurePlan{Gold: defender.ComputePlunderedGold(town)}, ExploredBy: set.MakeSet[maplib.Wizard](),
	}
	return cityRuins
}

func damageTown(c *city.City, result cityResult, neutral bool, collateral int, roll func(int) int) (int, []building.Building) {
	people, structures := 2*collateral, collateral
	switch {
	case result == cityPillaged:
		people += 50
		structures += 50
	case result == cityCaptured && neutral:
		structures += 50
	case result == cityCaptured:
		people += 10
		structures += 10
	}
	lost := 0
	for range c.Citizens() - 1 {
		if roll(100) < min(50, people) {
			lost++
		}
	}
	c.Population -= lost * 1000
	destroyed := c.DamageBuildings(min(75, structures), roll)
	c.ResetCitizens()
	return lost, destroyed
}
