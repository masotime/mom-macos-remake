package player

import "github.com/kazzmir/master-of-magic/game/magic/data"

// TravelMode describes the moving party. The human order screen splits
// selected troops first. Inactive ship passengers still occupy berths.
type TravelMode struct {
	Forester, Mountaineer, Pathfinding, Flying, Sailing, Swimming bool
	Count, Riders, Capacity                                       int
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
		mode.Capacity += int(u.GetAbilityValue(data.AbilityTransport))
		if u.IsLandWalker() {
			mode.Riders++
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

func (m TravelMode) CanBoard(other TravelMode) bool {
	return m.CanMerge(other) && other.Capacity > 0 && m.Riders+other.Riders <= m.Capacity+other.Capacity
}
