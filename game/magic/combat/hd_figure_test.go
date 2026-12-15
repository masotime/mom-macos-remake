package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestGuardAnimation(t *testing.T) {
	c := CombatScreen{meleeStart: 270, moveStart: 94}
	u := ArmyUnit{Moving: true}
	for i := range 7 {
		c.Counter = c.moveStart + uint64(i*4)
		if c.guardPose(&u) != 1+i%6 {
			t.Fatalf("unexpected frame in walk cycle at %d", i)
		}
	}
	c.Counter = c.meleeStart + 21
	u = ArmyUnit{Attacking: true}
	if c.guardPose(&u) != 9 {
		t.Fatal("contact frame out of sync with damage")
	}
	u = ArmyUnit{Defending: true}
	if c.guardPose(&u) != 11 {
		t.Fatal("missing guard reaction")
	}
	c.Counter = c.meleeStart + 60
	if c.guardPose(&u) != 0 {
		t.Fatal("guard did not return to rest")
	}
}

func TestRestingFlyers(t *testing.T) {
	c := CombatScreen{Counter: 15}
	for _, u := range units.AllUnits {
		if !u.Flying {
			continue
		}
		unit := ArmyUnit{Unit: units.MakeOverworldUnitFromUnit(u, 0, 0, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})}
		if c.guardPose(&unit) != 4 {
			t.Errorf("%s does not fly at rest", u.Name)
		}
		unit.WebHealth = 1
		if c.guardPose(&unit) != 0 {
			t.Errorf("%s still flies in a web", u.Name)
		}
		unit.WebHealth = 0
		unit.Curses = []data.UnitEnchantment{data.UnitCurseBlackSleep}
		if c.guardPose(&unit) != 0 {
			t.Errorf("%s still flies asleep", u.Name)
		}
	}
}
