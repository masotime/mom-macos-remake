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
	town.ProducingBuilding = building.BuildingHousing
	if !town.Buildings.Contains(building.BuildingBarracks) {
		town.ProducingBuilding = building.BuildingBarracks
		return
	}
	roster, structures := productionMenu(town.ComputePossibleUnits(), town.ComputePossibleBuildings(false).Values())
	var choices []productionChoice
	if guards < 6+roll(15) {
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
	var out []raidTarget
	for _, enemy := range services.GetEnemies(self) {
		for _, town := range enemy.Cities {
			out = append(out, raidTarget{town, enemy.IsHuman(), len(enemy.GetUnits(town.X, town.Y, town.Plane))})
		}
	}
	slices.SortFunc(out, func(a, b raidTarget) int { return cmp.Compare(a.town.Founded, b.town.Founded) })
	return out
}

func targetScore(t raidTarget, distance, difficulty int) int {
	score := 10 - t.defenders - distance
	if t.human {
		score += 5 * max(0, difficulty-2)
	}
	return score
}

// NPC_Destinations scores towns on the same plane. Retain a marching
// order unless a better town is adjacent or the destination has gone.
func raidPath(self *player.Player, stack *player.UnitStack, services player.AIServices, targets []raidTarget) pathfinding.Path {
	world := services.GetMap(stack.Plane())
	here := image.Pt(stack.X(), stack.Y())
	var current image.Point
	ordered := len(stack.CurrentPath) > 0
	if ordered {
		current = stack.CurrentPath[len(stack.CurrentPath)-1]
	}
	type candidate struct {
		dest   image.Point
		score  int
		nearby bool
	}
	var candidates []candidate
	var existing *candidate
	difficulty := min(4, int(services.GetDifficulty()))
	for _, t := range targets {
		if t.town.Plane != stack.Plane() {
			continue
		}
		dst := image.Pt(t.town.X, t.town.Y)
		delta := image.Pt(world.XDistance(here.X, dst.X), dst.Y-here.Y)
		distance := maplib.OverlandRange(image.Point{}, delta)
		next := candidate{dst, targetScore(t, distance, difficulty), world.WrapDistance(here, dst) <= 1}
		if ordered && current == dst {
			existing = &next
		}
		candidates = append(candidates, next)
	}
	slices.SortStableFunc(candidates, func(a, b candidate) int { return cmp.Compare(b.score, a.score) })
	// Neutral bands have their own destination list and can route on
	// actual terrain. They do not reveal it to any wizard.
	var landOnly = stack.AnyLandWalkers() && !stack.AllFlyers()
	var sameLand func(image.Point) bool
	if landOnly {
		sameLand = world.Map.FindContinent(here.X, here.Y).Contains
	}
	for _, c := range candidates {
		if existing != nil && (!c.nearby || c.score <= existing.score) {
			continue
		}
		if landOnly && !sameLand(c.dest) {
			continue
		}
		path, ok := services.FindPath(here.X, here.Y, c.dest.X, c.dest.Y, self, stack, nil)
		if ok && len(path) > 0 {
			return path
		}
	}
	if existing != nil {
		return stack.CurrentPath
	}
	return nil
}

func (r *RaiderAI) Update(self *player.Player, services player.AIServices) []player.AIDecision {
	targets := raidTargets(self, services)
	var orders []player.AIDecision
	for _, s := range self.Stacks {
		if s.IsEmpty() || s.OutOfMoves() || self.FindCity(s.X(), s.Y(), s.Plane()) != nil {
			continue
		}
		orders = append(orders, &player.AIMoveStackDecision{Stack: s, Path: raidPath(self, s, services, targets)})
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
