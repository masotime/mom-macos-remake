package main

import (
	"fmt"
	"image"
	"math/rand/v2"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// The area is shared with neutral placement. Remove each claimed square
// immediately and keep user-painted deposits free of starting towns.
type startingSites struct {
	area   [2]game.CityValidArea
	marked [2][]image.Point
}

func campaignSites(g *game.Game, layout *maplib.WorldLayout) startingSites {
	var sites startingSites
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		area := g.MakeCityValidArea(plane)
		if layout != nil {
			l := layout.Plane(plane)
			for _, d := range l.Deposits {
				delete(area, d.At)
			}
			for _, p := range l.Starts {
				if area[p] {
					sites.marked[plane] = append(sites.marked[plane], p)
				}
			}
		}
		sites.area[plane] = area
	}
	return sites
}

func homePlane(w setup.WizardCustom) data.Plane {
	if w.RetortEnabled(data.RetortMyrran) {
		return data.PlaneMyrror
	}
	return data.PlaneArcanus
}

func (s startingSites) checkRoster(human setup.WizardCustom, rivals []setup.WizardCustom) error {
	var need [2]int
	need[homePlane(human)]++
	for _, w := range rivals {
		need[homePlane(w)]++
	}
	for plane, count := range need {
		if room := len(s.area[plane]); room < count {
			return fmt.Errorf("%s needs %d capital sites and has %d. Add empty land in Map Studio or choose another map.", data.Plane(plane), count, room)
		}
	}
	return nil
}

func (s *startingSites) choose(g *game.Game, plane data.Plane) (int, int) {
	if points := s.marked[plane]; len(points) > 0 {
		i := rand.IntN(len(points))
		p := points[i]
		points[i] = points[len(points)-1]
		s.marked[plane] = points[:len(points)-1]
		return p.X, p.Y
	}
	return findCityLocation(g, plane, s.area[plane])
}

// DOS tests the city radius before coast autotiling, deposits, and rivers.
func capitalCapacity(m *maplib.Map, p image.Point) int {
	halves := 0
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			if dx*dx+dy*dy == 8 {
				continue
			}
			switch m.GetTile(p.X+dx, p.Y+dy).Tile.TerrainType() {
			case terrain.NatureNode, terrain.SorceryNode:
				halves += 4
			case terrain.Grass:
				halves += 3
			case terrain.Forest, terrain.Hill:
				halves++
			}
		}
	}
	return halves / 2
}

func findCityLocation(g *game.Game, plane data.Plane, area game.CityValidArea) (int, int) {
	m := g.GetMap(plane)
	cities := g.Model.AllCities()
	minPop := 8 - len(cities)/3
	encounters := m.GetEncounterLocations()
	type candidate struct {
		p              image.Point
		distance, site int
	}
	var candidates []candidate
	farthest := candidate{distance: -1}
	for p, free := range area {
		if !free {
			continue
		}
		c := candidate{p: p, distance: m.Width() + m.Height(), site: 4}
		for _, other := range cities {
			if other.Plane == plane {
				c.distance = min(c.distance, m.WrapDistance(p, image.Pt(other.X, other.Y)))
			}
		}
		if c.distance > farthest.distance {
			farthest = c
		}
		if p.X >= m.Width()-3 || p.Y >= m.Height()-3 || c.distance < 10 || capitalCapacity(m, p) < minPop {
			continue
		}
		for _, q := range encounters {
			c.site = min(c.site, m.WrapDistance(p, q))
		}
		candidates = append(candidates, c)
	}
	// Relax spacing with the original lower bound. Draw uniformly among
	// acceptable locations instead of choosing the richest of ten samples.
	rand.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	for i := 0; i <= 6; i++ {
		for _, c := range candidates {
			if c.distance >= max(10, 15-i) && c.site >= max(1, (7-i)/2) {
				return c.p.X, c.p.Y
			}
		}
	}
	// On a crowded handcrafted map use the furthest available tile.
	return farthest.p.X, farthest.p.Y
}

func neutralRace(plane data.Plane, forest bool, roll func(int) int) data.Race {
	races := data.ArcanianRaces()
	if plane == data.PlaneMyrror {
		races = data.MyrranRaces()
	}
	race := races[roll(len(races))]
	if race == data.RaceHighElf && !forest {
		return data.RaceHighMen
	}
	return race
}

// Roll a local race even when the continent's preference overrides it.
func neutralTownRace(plane data.Plane, forest bool, native data.Race, roll func(int) int) data.Race {
	local := neutralRace(plane, forest, roll)
	if roll(4) != 0 && native != data.RaceNone {
		return native
	}
	return local
}

func townBuildings(town *city.City) {
	allowed := town.GetBuildableBuildings()
	for _, grant := range []struct {
		size int
		kind building.Building
	}{
		{2, building.BuildingBarracks}, {3, building.BuildingSmithy}, {4, building.BuildingBuildersHall},
		{5, building.BuildingArmory}, {7, building.BuildingGranary}, {8, building.BuildingStables},
		{10, building.BuildingCityWalls},
	} {
		if town.Citizens() < grant.size || !allowed.Contains(grant.kind) {
			continue
		}
		ready := true
		for _, dep := range town.BuildingInfo.Dependencies(grant.kind) {
			if !town.Buildings.Contains(dep) {
				ready = false
			}
		}
		if ready {
			town.Buildings.Insert(grant.kind)
		}
	}
}

func townGarrison(town *city.City) []units.Unit {
	melee, ranged := units.UnitNone, units.UnitNone
	for _, u := range town.ComputePossibleUnits() {
		if u.Race != town.Race || u.HasAbility(data.AbilityCreateOutpost) || u.HasAbility(data.AbilityConstruction) || u.HasAbility(data.AbilityTransport) {
			continue
		}
		if u.RangedAttackPower > 0 {
			ranged = u
		} else {
			melee = u
		}
	}
	if ranged.IsNone() {
		ranged = melee
	}
	var guards []units.Unit
	for _, u := range []units.Unit{melee, ranged} {
		if !u.IsNone() {
			for range town.Citizens() / 4 {
				guards = append(guards, u)
			}
		}
	}
	return guards
}

func openNeutralSite(m *maplib.Map, p image.Point, towns []*city.City, sites []image.Point) bool {
	for _, town := range towns {
		q := image.Pt(town.X, town.Y)
		if town.Buildings.Contains(building.BuildingFortress) && maplib.OverlandRange(p, q) < 5 {
			return false
		}
		if m.Plane == town.Plane && m.WrapDistance(p, q) < 4 {
			return false
		}
	}
	for _, q := range sites {
		if maplib.OverlandRange(p, q) < 4 {
			return false
		}
	}
	return true
}

// A half-step rounds toward the second town. Reversing the line can
// send the road across water, so always start with the older town.
func neutralRoadEndpoints(owner *player.Player) [2][]image.Point {
	var byPlane [2][]image.Point
	for _, town := range owner.GetCities() {
		byPlane[town.Plane] = append(byPlane[town.Plane], image.Pt(town.X, town.Y))
	}
	return byPlane
}

func initializeNeutralPlayer(g *game.Game, arcanus, myrror game.CityValidArea) *player.Player {
	owner := g.AddPlayer(setup.WizardCustom{Name: "Raiders", Base: data.WizardMerlin, Race: data.RaceBarbarian, Banner: data.BannerBrown}, false)
	owner.AIBehavior = ai.MakeRaiderAI()
	owner.TaxRate = fraction.Zero()
	difficulty := g.Model.Settings.Difficulty
	for _, m := range []*maplib.Map{g.Model.ArcanusMap, g.Model.MyrrorMap} {
		area := arcanus
		if m.Plane == data.PlaneMyrror {
			area = myrror
		}
		sites := m.GetEncounterLocations()
		towns := g.Model.AllCities()
		native := make(map[image.Point]data.Race)
		// DOS rolls slots 1..199 before the first site, including unused
		// landmasses. Painted maps can have more independent islands.
		continents := m.Map.FindContinents()
		for i := range max(199, len(continents)) {
			race := neutralRace(m.Plane, false, dice.IntN)
			if i >= len(continents) {
				continue
			}
			for _, p := range continents[i].Values() {
				native[p] = race
			}
		}
		placed := 0
		for tries := 1; tries <= 1000 && placed < 15; tries++ {
			p := image.Pt(4+dice.IntN(m.Width()-6), 4+dice.IntN(m.Height()-6))
			if tries == 1000 {
				break
			}
			if !area[p] || !openNeutralSite(m, p, towns, sites) {
				continue
			}
			forest := m.GetTile(p.X, p.Y).Tile.TerrainType() == terrain.Forest
			race := neutralTownRace(m.Plane, forest, native[p], dice.IntN)
			town := city.MakeCity(g.SuggestCityName(race), p.X, p.Y, race, g.Model.BuildingInfo, m, g.Model, owner)
			town.Plane = m.Plane
			pop := 2 + dice.IntN(4)
			if difficulty >= data.DifficultyAverage {
				pop++
			}
			if difficulty > data.DifficultyAverage && dice.IntN(5) == 0 {
				pop = 2 + dice.IntN(10)
			}
			town.Population = 1000 * pop
			town.ProducingBuilding = building.BuildingNone // neutral governor assigns the opening project
			town.ProducingUnit = units.UnitNone
			townBuildings(town)
			town.Farmers = town.Citizens()
			town.ResetCitizens()
			owner.AddCity(town)
			m.SetRoad(p.X, p.Y, m.Plane == data.PlaneMyrror)
			for _, u := range townGarrison(town) {
				owner.AddUnit(units.MakeOverworldUnitFromUnit(u, p.X, p.Y, m.Plane, owner.Wizard.Banner, owner.MakeExperienceInfo(), owner.MakeUnitEnchantmentProvider()))
			}
			area[p] = false
			towns = append(towns, town)
			placed++
		}
	}
	return owner
}
