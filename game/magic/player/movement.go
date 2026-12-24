package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// TravelMode describes the moving party. The human order screen splits
// selected troops first. Inactive ship passengers still occupy berths.
type TravelMode struct {
	Forester, Mountaineer, Pathfinding, Flying, Sailing, Swimming bool
	Count, Riders, Heroes, Ships, Capacity                        int
}

func (s *UnitStack) Travel() TravelMode {
	mode := TravelMode{Count: len(s.units)}
	allSpirits, allFlying := mode.Count > 0, mode.Count > 0
	for _, u := range s.units {
		spirit := u.HasAbility(data.AbilityNonCorporeal)
		allSpirits = allSpirits && spirit
		allFlying = allFlying && u.IsFlying() && !spirit
		mode.Flying = mode.Flying || u.HasAbility(data.AbilityWindWalking) || u.IsFlying() && u.IsTransport()
		mode.Sailing = mode.Sailing || u.IsSailing() && !u.IsFlying()
		mode.Forester = mode.Forester || u.HasAbility(data.AbilityForester)
		mode.Mountaineer = mode.Mountaineer || u.HasAbility(data.AbilityMountaineer)
		mode.Pathfinding = mode.Pathfinding || u.HasAbility(data.AbilityPathfinding)
		// The Go roster also sets Swimming on ships for terrain travel.
		// The original separate Swimming flag is clear on all hulls.
		if u.IsSailing() && !u.HasEnchantment(data.UnitEnchantmentWaterWalking) && !u.IsFlying() && !u.HasAbility(data.AbilityWindWalking) {
			mode.Ships++
		}
		mode.Capacity += int(u.GetAbilityValue(data.AbilityTransport))
		if u.IsLandWalker() {
			mode.Riders++
			if u.IsHero() {
				mode.Heroes++
			}
		}
	}
	mode.Flying = mode.Flying || allFlying
	mode.Pathfinding = mode.Pathfinding || allSpirits || mode.Forester && mode.Mountaineer
	mode.Swimming = mode.Count > 0 && mode.Riders == 0 && !mode.Sailing
	return mode
}

func (m TravelMode) CanMerge(other TravelMode) bool {
	return m.Count+other.Count <= data.MaxUnitsInStack
}

// MainScr checks all non-swimming ships, then discounts only the first
// ship. Heroes require water transport but occupy no berth.
func (m TravelMode) berthsLeft(other TravelMode) int {
	load := m.Riders + other.Riders - m.Heroes - other.Heroes + max(0, m.Ships+other.Ships-1)
	return m.Capacity + other.Capacity - load
}

// FreeBerths counts ordinary land units that can still join this fleet.
func (m TravelMode) FreeBerths() int {
	return max(0, min(data.MaxUnitsInStack-m.Count, m.berthsLeft(TravelMode{})))
}

func (m TravelMode) CanBoard(other TravelMode) bool {
	return m.CanMerge(other) && other.Capacity > 0 && m.berthsLeft(other) >= 0
}

// Army_Moves2 uses the first participating carrier, even when the
// passengers have already exhausted their own movement.
func (s *UnitStack) travelLeader() units.StackUnit {
	for _, u := range s.units {
		if s.active[u] && u.GetBusy() == units.BusyStatusNone && (u.IsTransport() || u.HasAbility(data.AbilityWindWalking)) {
			return u
		}
	}
	return nil
}

func (s *UnitStack) travelAllowance(full bool) fraction.Fraction {
	points := func(u units.StackUnit) fraction.Fraction {
		if full {
			return u.GetMovementSpeed(true)
		}
		return u.GetMovesLeft(true)
	}
	if leader := s.travelLeader(); leader != nil {
		return points(leader)
	}
	var slowest fraction.Fraction
	found := false
	for _, u := range s.units {
		if s.active[u] && u.GetBusy() == units.BusyStatusNone {
			n := points(u)
			if !found || n.LessThan(slowest) {
				found = true
				slowest = n
			}
		}
	}
	if !found {
		return fraction.Zero()
	}
	return slowest
}

func (s *UnitStack) TravelSpeed() fraction.Fraction { return s.travelAllowance(true) }

// Stranded returns the living passengers who cannot stay afloat after
// a battle or upkeep loss. A hero still needs a surviving ship.
func (s *UnitStack) Stranded() []units.StackUnit {
	capacity := 0
	for _, u := range s.units {
		if u.GetHealth() <= 0 {
			continue
		}
		if u.HasAbility(data.AbilityWindWalking) {
			return nil
		}
		capacity += int(u.GetAbilityValue(data.AbilityTransport))
	}
	var out []units.StackUnit
	used := 0
	for _, u := range s.units {
		if u.GetHealth() <= 0 || !u.IsLandWalker() {
			continue
		}
		if u.IsHero() && capacity > 0 {
			continue
		}
		if used < capacity {
			used++
			continue
		}
		out = append(out, u)
	}
	return out
}

// CombinedArmy is a snapshot of the groups on one square. The actual troops
// still belong to their groups. Add and remove them through those groups.
func CombinedArmy(groups []*UnitStack) *UnitStack {
	switch len(groups) {
	case 0:
		return nil
	case 1:
		return groups[0]
	}
	var all []units.StackUnit
	for _, group := range groups {
		all = append(all, group.units...)
	}
	return MakeUnitStackFromUnits(all)
}

func (p *Player) ArmyAt(x, y int, plane data.Plane) *UnitStack {
	return CombinedArmy(p.FindAllStacks(x, y, plane))
}

// CanSummonIsland counts every formation on the landing square.
func (p *Player) CanSummonIsland(world AIServices, x, y int, plane data.Plane) bool {
	m := world.GetMap(plane)
	if m == nil || !p.IsTileExplored(x, y, plane) || !m.IsWater(x, y) {
		return false
	}
	_, owner := world.FindStack(x, y, plane)
	return owner == nil || (owner == p && len(p.GetUnits(x, y, plane)) < data.MaxUnitsInStack)
}

// New recruits and arrivals must not inherit another company's destination.
func (p *Player) StationaryStack(x, y int, plane data.Plane, except *UnitStack) *UnitStack {
	for _, s := range p.Stacks {
		if s != except && len(s.CurrentPath) == 0 && s.X() == x && s.Y() == y && s.Plane() == plane {
			return s
		}
	}
	return nil
}
