package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func floatingIsland(u units.StackUnit) bool {
	raw := u.GetRawUnit()
	return raw.Equals(units.FloatingIsland)
}

func battleArmy(owner *player.Player, stack *player.UnitStack, landscape combat.CombatLandscape) *combat.Army {
	army := &combat.Army{Player: owner}
	water := landscape == combat.CombatLandscapeWater
	island, wind := false, false
	if water {
		for _, u := range stack.Units() {
			island = island || floatingIsland(u)
			wind = wind || u.HasAbility(data.AbilityWindWalking)
		}
	}
	army.Island = island
	for _, u := range stack.Units() {
		if !owner.IsHuman() {
			interruptOrders(u)
		}
		if floatingIsland(u) || !water && u.IsSailing() && !u.IsFlying() ||
			water && u.IsLandWalker() && !island && !wind {
			army.AddNoncombatant(u)
			continue
		}
		bound := island && u.IsLandWalker()
		army.AddUnit(u).OnFloatingIsland = bound
	}
	return army
}

// Once combat spells expire, the remaining fleet may no longer support
// everyone. A recalled unit is already safe and cannot carry anyone else.
func resolveFleet(stack *player.UnitStack, recalled []units.StackUnit) int {
	if len(recalled) > 0 {
		here := slices.DeleteFunc(stack.Units(), func(u units.StackUnit) bool { return slices.Contains(recalled, u) })
		stack = player.MakeUnitStackFromUnits(here)
	}
	stranded := stack.Stranded()
	for _, u := range stranded {
		u.AdjustHealth(-u.GetHealth())
	}
	return len(stranded)
}

// A square can contain several groups with different orders. Temporary
// encounter guards are never part of the neutral player's standing army.
func defenseGroups(owner *player.Player, contacted *player.UnitStack) []*player.UnitStack {
	if !owner.OwnsStack(contacted) {
		return []*player.UnitStack{contacted}
	}
	x, y, z := contacted.X(), contacted.Y(), contacted.Plane()
	// An arriving attacker already occupies the destination during
	// resolution. Gather the defenders present before that temporary
	// collision, even if one group had orders on the opposite plane.
	if m, ok := owner.GlobalEnchantmentsProvider.(*GameModel); ok && m.openPassage(x, y) {
		local := owner.RegisteredAt(x, y, z)
		other := owner.RegisteredAt(x, y, z.Opposite())
		all := append(local, other...)
		if player.CombinedArmy(all).Size() <= data.MaxUnitsInStack {
			return all
		}
		return local
	}
	return owner.FindAllStacks(x, y, z)
}
