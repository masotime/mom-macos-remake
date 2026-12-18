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

func TestContinuousIdlePoses(t *testing.T) {
	for _, raw := range []units.Unit{units.GreatWyrm, units.FireElemental, units.SkyDrake} {
		r := NewRehearsal(raw, units.OrcSwordsmen, data.BannerBlue, data.BannerGreen)
		view := RehearsalView{Motion: Rest, Facing: units.FacingDownLeft, Figures: 1}
		seen := map[int]bool{}
		r.screen.Model.SelectedUnit = r.target
		for tick := range Rest.Ticks() {
			frame, _ := r.Pose(view, tick)
			seen[frame] = true
			r.actor.Moving = true
			r.screen.moveStart = uint64(tick)
			if got := r.screen.guardPose(r.actor); got != frame {
				t.Fatalf("%s restarts motion on takeoff at %d: got %d, want %d", raw.Name, tick, got, frame)
			}
		}
		if len(seen) != 6 || seen[0] {
			t.Fatalf("%s idle cycle %v", raw.Name, seen)
		}
		view.Motion = Strike
		if frame, _ := r.Pose(view, 30); frame != 9 {
			t.Fatalf("%s lost its strike pose", raw.Name)
		}
		r.Close()
	}
	u := units.MakeOverworldUnit(units.HighElfSwordsmen, 0, 0, data.PlaneArcanus)
	u.AddEnchantment(data.UnitEnchantmentFlight)
	c := CombatScreen{Counter: 21}
	if c.guardPose(&ArmyUnit{Unit: u}) != 0 {
		t.Fatal("Flight made ground troops march in place")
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
		unit.Curses = nil
		unit.ground(data.UnitCurseWeb)
		if c.guardPose(&unit) != 0 {
			t.Errorf("%s still flaps after grounding", u.Name)
		}
	}
}
