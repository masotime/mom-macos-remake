package combat

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Movement costs are half-points. Resolve flight, web, and water walking once
// per search, since a path may be requested on every pointer movement.
type battleTravel struct {
	field                        *CombatModel
	air, swim, sail, throughWall bool
}

func (u *ArmyUnit) travel() battleTravel {
	return battleTravel{field: u.Model, air: u.IsFlying() || u.CanTeleport(),
		throughWall: u.CanTraverseWall(), swim: u.IsSwimmer() || u.HasAbility(data.AbilityNonCorporeal), sail: u.Unit.IsSailing()}
}

func (v battleTravel) terrain(t *Tile) int {
	switch {
	case t == nil:
		return 0
	case v.air:
		return 2
	case v.field.Landscape == CombatLandscapeWater && !t.Island:
		if v.sail || v.swim {
			return 2
		}
		return 0
	case t.Mud:
		return 12
	case v.sail && !v.swim:
		return 0
	case t.Road || t.Island:
		return 1
	case t.Rough:
		return 4
	default:
		return 2 + t.Obstacles
	}
}

func diagonalFee(from, to image.Point) int {
	if from.X != to.X && from.Y != to.Y {
		return 1
	}
	return 0
}

// A manual order requires enough points to get to the edge of the destination,
// including the diagonal surcharge, then allows the last step on credit.
func (v battleTravel) step(left fraction.Fraction, from, to image.Point) (fraction.Fraction, bool) {
	if diagonalFee(from, to) > 0 && !left.GreaterThan(fraction.Make(1, 2)) {
		return left, false
	}
	return v.advance(left, from, to)
}

// Auto can start a step with any movement left. Manual paths have
// already passed the additional check in step before being issued.
// Both pay the entire cost, including the diagonal half-point.
func (v battleTravel) advance(left fraction.Fraction, from, to image.Point) (fraction.Fraction, bool) {
	cost := v.terrain(v.field.GetTile(to.X, to.Y))
	fee := diagonalFee(from, to)
	if cost == 0 || !left.GreaterThan(fraction.Zero()) {
		return left, false
	}
	return left.Subtract(fraction.Make(cost+fee, 2)).Max(fraction.Zero()), true
}

func (u *ArmyUnit) CanFollowPath(path pathfinding.Path, infiniteMovement bool) bool {
	if len(path) == 0 {
		return false
	}
	v := u.travel()
	left := u.MovesLeft
	for i := 1; i < len(path); i++ {
		if infiniteMovement {
			// Planning beyond this turn still needs valid ground. The
			// deck costs half a move and open sea has no walking cost.
			if v.terrain(v.field.GetTile(path[i].X, path[i].Y)) == 0 {
				return false
			}
			continue
		}
		var ok bool
		if left, ok = v.step(left, path[i-1], path[i]); !ok {
			return false
		}
	}
	return true
}

func (m *CombatModel) canTeleportTo(u *ArmyUnit, x, y int) bool {
	if !m.canOccupy(x, y) {
		return false
	}
	// Instant movement uses the flying range map, with 20 half-points
	// including diagonal steps, but only actually spends one point.
	dx, dy := abs(x-u.X), abs(y-u.Y)
	return 2*max(dx, dy)+min(dx, dy)-2 < 20
}

func (m *CombatModel) clearPaths() {
	for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		if a != nil {
			for _, u := range a.units {
				clear(u.Paths)
			}
		}
	}
}

// An ordinary city can deploy a defender on the central square.
// Outposts, fortresses and encounter structures reserve that spot.
func (z ZoneType) ordinaryCity() bool {
	return z.City != nil && !z.City.Outpost && (z.City.Buildings == nil || !z.City.HasFortress())
}

func (m *CombatModel) structureAt(x, y int) bool {
	if m.Zone.Site != nil {
		return image.Pt(x, y) == boardPoint(6, 11) && (m.Zone.Encounter != ZoneNone || (m.Zone.City != nil && !m.Zone.ordinaryCity()))
	}
	return x == TownCenterX && y == TownCenterY && m.Zone.Encounter != ZoneNone
}

// Wall obstacles are fixed for the whole order, based on where it starts.
// From outside, block the standing segments. From inside, block the ring
// immediately beyond them. A corner protects both faces and its diagonal.
func (v battleTravel) wallBlocker(x, y int) func(int, int) bool {
	m := v.field
	if v.throughWall {
		return m.ContainsWallTower
	}
	inside := func(x, y int) bool {
		return m.InsideCityWall(x, y) || m.IsCloudTile(x, y)
	}
	closed := func(x, y int) bool {
		return m.IsCloudTile(x, y) || m.ContainsWall(x, y) && !m.IsCityWallGate(x, y)
	}
	if !inside(x, y) {
		return closed
	}

	// Locate the defended rectangle once. Custom arenas can offset it.
	town := image.Rect(x, y, x+1, y+1)
	for inside(town.Min.X-1, y) {
		town.Min.X--
	}
	for inside(town.Max.X, y) {
		town.Max.X++
	}
	for inside(x, town.Min.Y-1) {
		town.Min.Y--
	}
	for inside(x, town.Max.Y) {
		town.Max.Y++
	}
	ring := town.Inset(-1)
	return func(x, y int) bool {
		p := image.Pt(x, y)
		if p.In(town) {
			return m.ContainsWallTower(x, y)
		}
		if !p.In(ring) {
			return false
		}
		return closed(max(town.Min.X, min(x, town.Max.X-1)), max(town.Min.Y, min(y, town.Max.Y-1)))
	}
}
