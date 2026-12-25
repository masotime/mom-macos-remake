package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// A nil fog map is the neutral raiders' unrestricted planner. A wizard
// should not learn the shape of an island or a hidden patrol from a route.
func (m *GameModel) FindPath(oldX, oldY, newX, newY int, owner *player.Player, stack player.PathStack, fog data.FogMap) (pathfinding.Path, bool) {
	return m.findPath(oldX, oldY, newX, newY, owner, stack, fog, false)
}

// The order preview may price a crowded destination for a later turn.
// Intermediate squares, transport capacity and all executable steps
// still use the normal movement rules.
func (m *GameModel) findPath(oldX, oldY, newX, newY int, owner *player.Player, stack player.PathStack, fog data.FogMap, previewArrival bool) (pathfinding.Path, bool) {
	plane := stack.Plane()
	world := m.GetMap(plane)
	if newY < 0 || newY >= world.Height() {
		return nil, false
	}
	start, end := image.Pt(world.WrapX(oldX), oldY), image.Pt(world.WrapX(newX), newY)
	if start == end {
		return nil, true
	}
	mode := stack.Travel()
	known := func(pt image.Point) bool { return fog == nil || fog.GetFog(pt.X, pt.Y) != data.FogTypeUnexplored }
	occupied := m.marchBlockers(owner, plane, fog, mode.Count)
	friendly := make(map[image.Point]player.TravelMode)
	for _, s := range owner.Stacks {
		if !owner.PresentOn(s, plane) {
			continue
		}
		pt := image.Pt(s.X(), s.Y())
		if pt != start {
			if _, found := friendly[pt]; found {
				friendly[pt] = owner.ArmyAt(pt.X, pt.Y, plane).Travel()
			} else {
				friendly[pt] = s.Travel()
			}
		}
	}
	cost := func(x, y int) float64 {
		if y < 0 || y >= world.Height() {
			return pathfinding.Infinity
		}
		pt := image.Pt(world.WrapX(x), y)
		if !known(pt) {
			if mode.Flying {
				return 1
			}
			if mode.Pathfinding && !mode.Sailing {
				return 0.5
			}
			// Prefer known routes. Actual passage is checked on arrival.
			return 4
		}
		if pt != end && (occupied[pt] || world.GetEncounter(pt.X, y) != nil) {
			return pathfinding.Infinity
		}
		other := friendly[pt]
		if pt != end {
			other.Capacity = 0
		} else if previewArrival {
			other.Count = 0 // only the nine-unit check is deferred
		}
		moves, ok := stepCost(mode, other, world, pt.X, y)
		if !ok {
			return pathfinding.Infinity
		}
		return moves.ToFloat()
	}
	route, ok := pathfinding.FindOverlandPath(start, end, world.Width(), world.Height(), !owner.IsHuman(), cost)
	if !ok {
		return nil, false
	}
	return route[1:], true
}

func (m *GameModel) ComputeTerrainCost(stack player.PathStack, sourceX, sourceY, x, y int, world *maplib.Map, getStack func(int, int) (player.PathStack, bool)) (fraction.Fraction, bool) {
	x = world.WrapX(x)
	if world.WrapX(sourceX) == x && sourceY == y {
		return fraction.Zero(), true
	}
	var other player.TravelMode
	if getStack != nil {
		if s, ok := getStack(x, y); ok {
			other = s.Travel()
		}
	}
	return stepCost(stack.Travel(), other, world, x, y)
}

// A meeting outside town with a transport in either group ends this
// march, even for self-propelled passengers. Recheck on the actual step
// because a friendly ship can have separate orders and leave before then.
func (m *GameModel) marchStep(owner *player.Player, stack *player.UnitStack, x, y int) (cost fraction.Fraction, allowed, boarding bool) {
	plane := stack.Plane()
	world := m.GetMap(plane)
	x = world.WrapX(x)
	party := stack.Travel()
	var other player.TravelMode
	if resident := owner.ArmyAt(x, y, plane); resident != nil {
		other = resident.Travel()
		boarding = (party.Capacity > 0 || other.Capacity > 0) && owner.FindCity(x, y, plane) == nil
		if boarding && !party.CanBoard(other) && !other.CanBoard(party) {
			return fraction.Zero(), false, false
		}
	}
	cost, allowed = stepCost(party, other, world, x, y)
	return cost, allowed, allowed && boarding
}

// Cost to enter a square. Orthogonal and diagonal steps have the same
// charge. There is no discount for leaving a road onto bare terrain.
func stepCost(party, other player.TravelMode, world *maplib.Map, x, y int) (fraction.Fraction, bool) {
	tile := world.GetTile(x, y)
	if !tile.Valid() || !party.CanMerge(other) {
		return fraction.Zero(), false
	}
	road, _ := tile.Extras[maplib.ExtraKindRoad].(*maplib.ExtraRoad)
	enchanted := road != nil && (road.Enchanted || world.Plane == data.PlaneMyrror)
	if party.Flying {
		// WIZARDS.EXE 0xceced requires both road flags.
		if enchanted {
			return fraction.Zero(), true
		}
		return fraction.FromInt(1), true
	}
	if party.Sailing {
		if tile.Tile.IsLand() || party.Riders-party.Heroes > party.Capacity || (other.Capacity > 0 && !party.CanBoard(other)) {
			return fraction.Zero(), false
		}
	} else {
		if tile.Tile.IsWater() && !party.Swimming {
			return fraction.FromInt(1), party.CanBoard(other)
		}
		// Pathfinding plus water travel uses a flat half move even on
		// enchanted roads. An all-spirit stack has both traits.
		if party.Pathfinding && party.Swimming {
			return fraction.Make(1, 2), true
		}
		if enchanted {
			return fraction.Zero(), true
		}
		if road != nil || party.Pathfinding {
			return fraction.Make(1, 2), true
		}
	}
	price, ok := world.Data.HalfMoves(tile.Tile, party.Forester, party.Mountaineer, party.Swimming, party.Sailing)
	if !ok {
		return fraction.Zero(), false
	}
	return fraction.Make(price, 2), true
}

func (m *GameModel) routeBlockers(owner *player.Player, plane data.Plane, fog data.FogMap) map[image.Point]bool {
	return m.marchBlockers(owner, plane, fog, 0)
}

func (m *GameModel) marchBlockers(owner *player.Player, plane data.Plane, fog data.FogMap, troops int) map[image.Point]bool {
	occupied := make(map[image.Point]bool)
	for _, enemy := range m.Players {
		if enemy == owner {
			continue
		}
		// Update_MovePathMap permits an attack en route in the lowest
		// three relation bands if the moving army is at least as large.
		// Count only visible defenders, including split companies.
		rel, met := enemy.GetDiplomaticRelation(owner)
		hostile := troops > 0 && !enemy.IsNeutral() && met && rel.VisibleRelation < -40
		if hostile && !owner.IsHuman() {
			// A rival may use the same opening as the player, but only
			// if the order can actually start combat on that square.
			hostile = !owner.IsNeutral() && !enemy.ProtectedFrom(owner) &&
				(m.GetAggressiveAI() || ai.MayMarch(owner, enemy, false))
		}
		var strength map[image.Point]int
		if hostile {
			strength = make(map[image.Point]int)
		}
		for _, s := range enemy.Stacks {
			if !enemy.PresentOn(s, plane) {
				continue
			}
			pt := image.Pt(s.X(), s.Y())
			if fog != nil {
				if fog.GetFog(pt.X, pt.Y) != data.FogTypeVisible {
					continue
				}
				s = s.EnemyView()
				if s == nil {
					continue
				}
			}
			if hostile {
				strength[pt] += s.Size()
				if strength[pt] <= troops {
					continue
				}
			}
			occupied[pt] = true
		}
		for _, c := range enemy.Cities {
			pt := image.Pt(c.X, c.Y)
			if c.Plane == plane && (fog == nil || fog.GetFog(pt.X, pt.Y) != data.FogTypeUnexplored) {
				occupied[pt] = true
			}
		}
	}

	return occupied
}

// The same map appears in the game, city screen, surveyor, engineer
// orders and spell targeting. Only filter enemy armies.
func (m *GameModel) appendMapStacks(out []*player.UnitStack, owner *player.Player, plane data.Plane) []*player.UnitStack {
	viewer := m.GetHumanPlayer()
	for _, s := range owner.Stacks {
		if !owner.PresentOn(s, plane) {
			continue
		}
		if owner != viewer {
			s = viewer.ObserveEnemyOn(s, plane)
		}
		if s != nil {
			out = append(out, s)
		}
	}
	return out
}
