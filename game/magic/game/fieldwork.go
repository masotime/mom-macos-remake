package game

import (
	"image"
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func constructionPoints(crew []units.StackUnit) int {
	total := 0
	for _, u := range crew {
		if !u.HasAbility(data.AbilityConstruction) {
			continue
		}
		total++
		if u.GetRace() == data.RaceDwarf {
			total++
		}
		if u.HasEnchantment(data.UnitEnchantmentEndurance) {
			total++
		}
	}
	return total
}

// Construction uses a distinct two-month entry for the land marker
// surviving on older maps. Its movement price still follows grassland.
func roadMonthsAt(tile terrain.Tile, points int) int {
	if points > 0 && tile.Index(data.PlaneArcanus) == terrain.IndexBugGrass {
		return max(1, 2/points)
	}
	return roadMonths(tile.TerrainType(), points)
}

func roadMonths(kind terrain.TerrainType, points int) int {
	if points <= 0 {
		return 0
	}
	base := 0
	switch kind {
	case terrain.Grass:
		base = 3
	case terrain.Desert, terrain.SorceryNode:
		base = 4
	case terrain.River, terrain.NatureNode:
		base = 5
	case terrain.Forest, terrain.Tundra, terrain.Hill:
		base = 6
	case terrain.Swamp, terrain.Mountain, terrain.Volcano, terrain.ChaosNode:
		base = 8
	default:
		return 0
	}
	return max(1, base/points)
}

// Automated travel uses a separate move order between work sites. The
// preview counts travel plus whole construction months for each section.
func (game *Game) ComputeRoadTime(path []image.Point, stack *player.UnitStack) int {
	var selected []units.StackUnit
	for _, u := range stack.ActiveUnits() {
		if u.HasAbility(data.AbilityConstruction) {
			selected = append(selected, u)
		}
	}
	crew := player.MakeUnitStackFromUnits(selected)
	points := constructionPoints(crew.Units())
	if points == 0 {
		return 0
	}
	world := game.GetMap(stack.Plane())
	months := 0
	prev := image.Pt(stack.X(), stack.Y())
	remaining := fraction.Zero()
	for _, pt := range path {
		if pt != prev {
			if remaining.IsZero() {
				months++
				remaining = crew.TravelSpeed()
			}
			price, _ := game.Model.ComputeTerrainCost(crew, prev.X, prev.Y, pt.X, pt.Y, world, nil)
			remaining = fraction.Zero().Max(remaining.Subtract(price))
		}
		if !world.ContainsRoad(pt.X, pt.Y) {
			tile := world.GetTile(pt.X, pt.Y)
			months += roadMonthsAt(tile.Tile, points)
			remaining = fraction.Zero()
		}
		prev = pt
	}
	return months
}

// Only the builders join the order. Leave the rest of a garrison at
// home and remember the work time assessed when a section begins.
func (game *Game) MaybeBuildRoads(stack *player.UnitStack, owner *player.Player) bool {
	var crew []units.StackUnit
	for _, u := range stack.Units() {
		if len(u.GetBuildRoadPath()) > 0 && u.HasAbility(data.AbilityConstruction) && u.GetBusy() == units.BusyStatusNone && !u.GetMovesLeft(true).IsZero() {
			crew = append(crew, u)
		}
	}
	if len(crew) == 0 {
		return false
	}
	route := crew[0].GetBuildRoadPath()
	world := game.GetMap(stack.Plane())
	here := image.Pt(stack.X(), stack.Y())
	for len(route) > 0 && route[0] == here && world.ContainsRoad(here.X, here.Y) {
		route = route[1:]
	}
	if len(route) == 0 {
		for _, u := range crew {
			u.SetBuildRoadPath(nil)
		}
		return false
	}
	if len(crew) < stack.Size() {
		moved := owner.SplitStack(stack, crew)
		if owner.SelectedStack == stack {
			owner.SelectedStack = moved
		}
		stack = moved
	}
	stack.CurrentPath = nil
	if route[0] == here {
		tile := world.GetTile(here.X, here.Y)
		turns := roadMonthsAt(tile.Tile, constructionPoints(crew))
		if turns == 0 {
			stack.SetBuildRoadPath(nil)
			return false
		}
		for _, u := range crew {
			u.SetBusy(units.BusyStatusBuildRoad)
			u.SetWorkTurns(turns)
			stack.SetActive(u, false)
			u.SetBuildRoadPath(route[1:])
		}
		return true
	}
	// Follow existing roads as far as the next construction square.
	i := 0
	for i < len(route)-1 && world.ContainsRoad(route[i].X, route[i].Y) {
		i++
	}
	stack.CurrentPath = route[:i+1]
	stack.SetBuildRoadPath(route[i:])
	stack.EnableMovers()
	return false
}

func fieldCrews(p *player.Player, job units.BusyStatus, required data.AbilityType) map[data.PlanePoint][]units.StackUnit {
	sites := make(map[data.PlanePoint][]units.StackUnit)
	for u := range p.Units() {
		if u.GetBusy() != job {
			continue
		}
		if !u.HasAbility(required) {
			u.SetBusy(units.BusyStatusNone)
			u.SetBuildRoadPath(nil)
			continue
		}
		pt := data.PlanePoint{X: u.GetX(), Y: u.GetY(), Plane: u.GetPlane()}
		sites[pt] = append(sites[pt], u)
	}
	return sites
}

// Old native saves stored an exponential work score per square. Recover
// elapsed months under the former crew formula once, then use unit counters.
func oldWork(pt data.PlanePoint, arcanus, myrror map[image.Point]float64, ratio float64, count int) int {
	work := arcanus
	if pt.Plane == data.PlaneMyrror {
		work = myrror
	}
	return int(math.Round(work[image.Pt(pt.X, pt.Y)] / math.Pow(ratio, float64(count))))
}

func (m *GameModel) DoBuildRoads(p *player.Player) {
	for pt, crew := range fieldCrews(p, units.BusyStatusBuildRoad, data.AbilityConstruction) {
		world := m.GetMap(pt.Plane)
		tile := world.GetTile(pt.X, pt.Y)
		kind := tile.Tile.TerrainType()
		points := constructionPoints(crew)
		turns := roadMonthsAt(tile.Tile, points)
		done := turns == 0 || tile.HasRoad()
		for _, u := range crew {
			left := u.WorkTurns()
			if left == 0 {
				// The old score always used the terrain family, even for the land marker.
				ratio := float64(roadMonths(kind, 1)) / float64(max(1, roadMonths(kind, 2)))
				left = turns - oldWork(pt, p.RoadWorkArcanus, p.RoadWorkMyrror, ratio, points)
			}
			u.SetWorkTurns(left - 1)
			done = done || left <= 1
		}
		if !done {
			continue
		}
		if turns > 0 && !tile.HasRoad() {
			world.SetRoad(pt.X, pt.Y, pt.Plane == data.PlaneMyrror)
			p.BuiltRoad(pt.X, pt.Y, pt.Plane)
		}
		for _, u := range crew {
			u.SetBusy(units.BusyStatusNone)
		}
	}
	clear(p.RoadWorkArcanus)
	clear(p.RoadWorkMyrror)
}

func (m *GameModel) DoPurify(p *player.Player) {
	for pt, crew := range fieldCrews(p, units.BusyStatusPurify, data.AbilityPurify) {
		world := m.GetMap(pt.Plane)
		previous := oldWork(pt, p.PurifyWorkArcanus, p.PurifyWorkMyrror, 5.0/3, len(crew))
		// The original checks the sum BEFORE advancing each unit. Even
		// four or more new priests therefore need a second turn.
		progress := 0
		for _, u := range crew {
			progress += u.WorkTurns() + previous
			u.SetWorkTurns(u.WorkTurns() + previous + 1)
		}
		if progress < 4 && world.HasCorruption(pt.X, pt.Y) {
			continue
		}
		world.RemoveCorruption(pt.X, pt.Y)
		for _, u := range crew {
			u.SetBusy(units.BusyStatusNone)
		}
	}
	clear(p.PurifyWorkArcanus)
	clear(p.PurifyWorkMyrror)
}

// The automatic route spends the rest of the turn entering a work site.
// A player who walks an engineer manually can still issue a fresh order.
func finishRoadTravel(stack *player.UnitStack) {
	for _, u := range stack.Units() {
		if route := u.GetBuildRoadPath(); len(route) > 0 && route[0] == image.Pt(u.GetX(), u.GetY()) {
			u.SetMovesLeft(true, fraction.Zero())
			stack.SetActive(u, false)
		}
	}
}
