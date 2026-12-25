package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

type RaiderAI struct {
	player.DefaultAIEvents
	Schedule RaidSchedule
}

func MakeRaiderAI() *RaiderAI { return &RaiderAI{} }

func (r *RaiderAI) PreTurn(*player.Player) {}

// The neutral player has an economy of its own. A town trains its
// garrison with local production. Incursions are a separate monthly roll.
func (r *RaiderAI) NewTurn(self *player.Player) {
	for _, town := range self.GetCities() {
		if town.Outpost {
			continue
		}
		guards := len(town.GetGarrison())
		if town.ProducingUnit.IsNone() && (town.ProducingBuilding == building.BuildingNone ||
			((town.ProducingBuilding == building.BuildingHousing || town.ProducingBuilding == building.BuildingTradeGoods) && dice.IntN(6) == 0)) {
			neutralProject(town, guards, dice.IntN)
		}
		each := 2
		if town.Race == data.RaceHalfling || town.Buildings.Contains(building.BuildingAnimistsGuild) {
			each = 3
		}
		town.Farmers = (town.ComputeSubsistenceFarmers() + guards + each - 1) / each
		town.ResetCitizens()
	}
	// A saved order from a previous owner or an old patrol must not send
	// the whole garrison out of town.
	for _, stack := range self.Stacks {
		if !stack.IsEmpty() && self.FindCity(stack.X(), stack.Y(), stack.Plane()) != nil {
			stack.CurrentPath = nil
		}
	}
}

func neutralProject(town *city.City, guards int, roll func(int) int) {
	town.ProducingUnit = units.UnitNone
	// The garrison die precedes even a compulsory first Barracks.
	train := guards < 6+roll(15)
	if !town.Buildings.Contains(building.BuildingBarracks) {
		town.ProducingBuilding = building.BuildingBarracks
		return
	}
	roster, structures := productionMenu(town.ComputePossibleUnits(), town.ComputePossibleBuildings(false).Values())
	var choices []productionChoice
	if train {
		for _, u := range roster {
			if u.IsSettlers() || u.HasAbility(data.AbilityTransport) || u.HasAbility(data.AbilityConstruction) {
				continue
			}
			w := u.ProductionCost / 10
			choices = append(choices, productionChoice{unit: u, structure: building.BuildingNone, weight: w * w})
		}
	} else {
		for _, b := range structures {
			if b == building.BuildingShipwrightsGuild || b == building.BuildingMaritimeGuild {
				continue
			}
			w := baseProjectWeight(town.BuildingInfo.BuildingInfo(b).Category)
			choices = append(choices, productionChoice{unit: units.UnitNone, structure: b, weight: w})
		}
	}
	choice := pickProject(choices, roll)
	town.ProducingUnit, town.ProducingBuilding = choice.unit, choice.structure
}

func baseProjectWeight(category int) int {
	switch category {
	case 1, 5, 6:
		return 15
	case 2:
		return 30
	default:
		return 10
	}
}

func (r *RaiderAI) ProducedUnit(town *city.City, self *player.Player) {
	town.ProducingUnit = units.UnitNone
	town.ProducingBuilding = building.BuildingNone
}

type raidTarget struct {
	town      *city.City
	human     bool
	defenders int
}

func raidTargets(self *player.Player, services player.AIServices) []raidTarget {
	owners := make(map[data.BannerType]*player.Player)
	for _, enemy := range services.GetEnemies(self) {
		owners[enemy.GetBanner()] = enemy
	}
	var out []raidTarget
	for _, town := range services.AllCities() {
		if enemy := owners[town.GetBanner()]; enemy != nil {
			out = append(out, raidTarget{town, enemy.IsHuman(), len(enemy.GetUnits(town.X, town.Y, town.Plane))})
		}
	}
	return out
}

func targetScore(t raidTarget, distance, difficulty int) int {
	score := 10 - t.defenders - distance
	if t.human {
		score += 5 * max(0, difficulty-2)
	}
	return score
}

// NPC_Destinations uses the first adjacent city in table order for
// diversions. Only the score wraps at the seam, not the adjacency test.
func raidGoal(world *maplib.Map, stack *player.UnitStack, targets []raidTarget, difficulty int) *city.City {
	here := at(stack)
	score := func(t raidTarget) int {
		return targetScore(t, world.WrapDistance(here, image.Pt(t.town.X, t.town.Y)), difficulty)
	}
	if len(stack.CurrentPath) > 0 {
		dest := stack.CurrentPath[len(stack.CurrentPath)-1]
		var current, adjacent raidTarget
		for _, t := range targets {
			if t.town.Plane != stack.Plane() {
				continue
			}
			pos := image.Pt(t.town.X, t.town.Y)
			if dest == pos {
				current = t
			}
			if adjacent.town == nil && pos.In(image.Rect(here.X-1, here.Y-1, here.X+2, here.Y+2)) {
				adjacent = t
			}
		}
		if current.town != nil {
			if adjacent.town != nil && score(adjacent) > score(current) {
				return adjacent.town
			}
			return current.town
		}
	}

	// Build_NPC_Stacks checks travel flags on every member, including
	// inactive troops. One ground unit restricts the band to its landmass.
	var sameLand func(image.Point) bool
	for _, u := range stack.Units() {
		if !independentCrosser(u) {
			sameLand = world.Map.FindContinent(here.X, here.Y).Contains
			break
		}
	}
	var best *city.City
	var high, examined int
	for _, t := range targets {
		if t.town.Plane != stack.Plane() || sameLand != nil && !sameLand(image.Pt(t.town.X, t.town.Y)) {
			continue
		}
		if value := score(t); best == nil || value > high {
			best, high = t.town, value
		}
		examined++
		if examined == 30 {
			break
		}
	}
	return best
}

// The neutral table stops reading units as soon as the 80th field
// square is recorded. A later rider can still receive the resulting
// order, but no longer changes the band's water-crossing flag.
func raidBands(self *player.Player, services player.AIServices) []squareArmy {
	return armyTable(slices.Collect(self.Units()), 80, func(pos data.PlanePoint) bool {
		town, _ := services.FindCity(pos.X, pos.Y, pos.Plane)
		return town != nil
	})
}

func raidOrder(self *player.Player, band squareArmy, services player.AIServices, targets []raidTarget) player.AIDecision {
	pos := band.at
	groups := self.RegisteredAt(pos.X, pos.Y, pos.Plane)
	stack := player.CombinedArmy(groups)
	if stack == nil || stack.OutOfMoves() {
		return nil
	}
	// Planning can run off the main thread. Use a private record for
	// targeting, and validate the complete live party again on dispatch.
	record := player.MakeUnitStackFromUnits(band.troops)
	record.CurrentPath = self.FindStackByUnit(band.troops[0]).CurrentPath
	goal := raidGoal(services.GetMap(pos.Plane), record, targets, min(4, int(services.GetDifficulty())))
	if goal == nil {
		return &FieldOrder{Action: DisbandRaid, From: pos, Members: stack.Units()}
	}
	dest := image.Pt(goal.X, goal.Y)
	if len(record.CurrentPath) != 0 && record.CurrentPath[len(record.CurrentPath)-1] == dest {
		// No new order. Existing parties keep their own destinations.
		return nil
	}
	path, ok := services.FindPath(pos.X, pos.Y, dest.X, dest.Y, self, stack, nil)
	if !ok || len(path) == 0 {
		path = stack.CurrentPath
	}
	if len(groups) == 1 {
		return &player.AIMoveStackDecision{Stack: stack, Path: path}
	}
	return &FieldOrder{Action: March, From: pos, Members: stack.Units(), Route: path, Target: dest}
}

func (r *RaiderAI) Update(self *player.Player, services player.AIServices) []player.AIDecision {
	targets := raidTargets(self, services)
	var orders []player.AIDecision
	for _, band := range raidBands(self, services) {
		if order := raidOrder(self, band, services, targets); order != nil {
			orders = append(orders, order)
		}
	}
	return orders
}

func (r *RaiderAI) PostUpdate(self *player.Player, services player.AIServices) {
	r.Schedule.advance(self, services, dice.IntN)
	for _, town := range self.GetCities() {
		garrison := town.GetGarrison()
		limit := town.Citizens()
		for _, b := range []building.Building{building.BuildingGranary, building.BuildingFarmersMarket} {
			if town.Buildings.Contains(b) {
				limit += 2
			}
		}
		if len(garrison) > limit {
			weakest := slices.MinFunc(garrison, func(a, b units.StackUnit) int {
				return cmp.Compare(a.GetRawUnit().StrategicCost(), b.GetRawUnit().StrategicCost())
			})
			self.RemoveUnit(weakest)
		}
	}
}

func (r *RaiderAI) ConfirmEncounter(*player.UnitStack, *maplib.ExtraEncounter) bool { return false }
func (r *RaiderAI) InvalidMove(*player.UnitStack)                                   {}
func (r *RaiderAI) MovedStack(_ *player.UnitStack, path pathfinding.Path) pathfinding.Path {
	return path
}
func (r *RaiderAI) ConfirmRazeTown(*city.City) bool                                       { return true }
func (r *RaiderAI) HandleMerchantItem(*player.Player, *artifact.Artifact, int) bool       { return false }
func (r *RaiderAI) HandleHireHero(*player.Player, *hero.Hero, int, bool, data.PlanePoint) {}
func (r *RaiderAI) HandleHireMercenaries(*player.Player, []*units.OverworldUnit, int)     {}
