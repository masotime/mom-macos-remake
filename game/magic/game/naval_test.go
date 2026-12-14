package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestNavalDeployment(t *testing.T) {
	_, n, _ := raidWorld()
	s := monsterStack(n, units.FloatingIsland, units.OrcSpearmen)
	a := battleArmy(n, s, combat.CombatLandscapeWater)
	if len(a.GetUnits()) != 1 || a.GetUnits()[0].Unit != s.Units()[1] {
		t.Fatal("an Island should deploy only its passengers")
	}
	u := a.GetUnits()[0]
	model := &combat.CombatModel{AttackingArmy: a, DefendingArmy: &combat.Army{}}
	u.Model = model
	if !u.IsIslandBound() || u.CanFollowPath(nil, true) || model.CanMoveTo(u, 2, 3, true) || model.MoveUnit(u, 2, 3) {
		t.Fatal("passenger walked off the island")
	}
	u.Unit.AddEnchantment(data.UnitEnchantmentFlight)
	if u.IsIslandBound() {
		t.Fatal("a newly flying unit is still bound")
	}
	a.Cleanup()
	resolveFleet(s, true)
	if s.Units()[0].GetHealth() > 0 || s.Units()[1].GetHealth() <= 0 {
		t.Fatal("loss of the island should spare a flyer")
	}
}

func TestWaterCombatCarriers(t *testing.T) {
	for _, test := range []struct {
		unit        units.Unit
		alone, wind bool
		want        int
	}{
		{units.Trireme, false, false, 1},
		{units.FloatingIsland, true, false, 0},
		{units.HighMenCavalry, false, true, 2},
	} {
		_, n, _ := raidWorld()
		s := monsterStack(n, test.unit)
		if !test.alone {
			s = monsterStack(n, units.OrcSpearmen)
		}
		if test.wind {
			s.Units()[0].AddEnchantment(data.UnitEnchantmentWindWalking)
		}
		a := battleArmy(n, s, combat.CombatLandscapeWater)
		if len(a.GetUnits()) != test.want {
			t.Errorf("%s had %d combatants", test.unit.Name, len(a.GetUnits()))
		}
		a.Cleanup()
		if test.alone {
			resolveFleet(s, true)
			if s.Units()[0].GetHealth() > 0 {
				t.Fatal("unguarded island escaped")
			}
		} else {
			resolveFleet(s, false)
			if s.Units()[1].GetHealth() <= 0 {
				t.Fatal("passengers drowned after winning with carrier intact")
			}
		}
	}
}
