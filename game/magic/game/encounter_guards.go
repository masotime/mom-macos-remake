package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Lair_Make_Guardians rebuilds each defender from its unit type at full
// strength. Both guard groups share nine slots, including on return
// visits. Ordinary units in a lair are reanimated casualties.
func encounterGuards(e *maplib.ExtraEncounter, x, y int, plane data.Plane) *player.UnitStack {
	guards := player.MakeUnitStack()
	for _, raw := range e.Units[:min(len(e.Units), data.MaxUnitsInStack)] {
		u := units.MakeOverworldUnit(raw, x, y, plane)
		if raw.Race != data.RaceFantastic {
			u.SetUndead()
		}
		guards.AddUnit(u)
	}
	return guards
}

// A drained attacker may join an existing type or start a second group.
// A third type is lost. The stack capacity was checked by FinishCombat.
func guardSlotAvailable(stack *player.UnitStack, unit units.Unit) bool {
	var first units.Unit
	two := false
	for i, guard := range stack.Units() {
		raw := guard.GetRawUnit()
		if raw.Equals(unit) {
			return true
		}
		if i == 0 {
			first = raw
		} else if !first.Equals(raw) {
			two = true
		}
	}
	return !two
}

func remainingGuards(stack *player.UnitStack) []units.Unit {
	var survivors []units.Unit
	for _, guard := range stack.Units() {
		if guard.GetHealth() > 0 {
			survivors = append(survivors, guard.GetRawUnit())
		}
	}
	return survivors
}
