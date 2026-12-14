package game

import (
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
		if floatingIsland(u) || !water && u.IsSailing() && !u.IsFlying() {
			continue
		}
		if water && u.IsLandWalker() && !island && !wind {
			continue
		}
		bound := island && u.IsLandWalker()
		army.AddUnit(u).OnFloatingIsland = bound
	}
	army.Reserved = len(stack.Units()) - len(army.GetUnits())
	return army
}

// Resolve before awarding fame and removing casualties, while we can
// still see which ships and Wind Walkers survived the battle.
func resolveFleet(stack *player.UnitStack, lost bool) {
	if lost {
		for _, u := range stack.Units() {
			if floatingIsland(u) {
				u.AdjustHealth(-u.GetHealth())
			}
		}
	}
	for _, u := range stack.Stranded() {
		u.AdjustHealth(-u.GetHealth())
	}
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
