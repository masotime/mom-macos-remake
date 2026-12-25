package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRevisitGuardians(t *testing.T) {
	for _, occupied := range []bool{false, true} {
		m, defender, _ := raidWorld()
		human := m.GetHumanPlayer()
		e := &maplib.ExtraEncounter{Type: maplib.EncounterTypeLair, Units: []units.Unit{units.Wraith, units.Wraith}}
		if occupied {
			e.Units = append(e.Units, units.Ghoul)
		}
		guards := encounterGuards(e, 5, 4, data.PlaneArcanus)
		initial := guards.Units()
		initial[0].AdjustHealth(-1)
		for _, u := range initial[1:] {
			u.AdjustHealth(-u.GetHealth())
		}
		battle := &combat.CombatModel{Zone: combat.ZoneType{Encounter: combat.ZoneLair}}
		for _, raw := range []units.Unit{units.HighMenSpearmen, units.HighMenSpearmen, units.HighMenSwordsmen} {
			u := armyMember(human, raw, 5)
			u.SetUndead()
			battle.UndeadUnits = append(battle.UndeadUnits, &combat.ArmyUnit{Unit: u})
		}
		raised := joinRaised(battle, defender, human, guards)
		e.Units = remainingGuards(guards)
		fresh := encounterGuards(e, 5, 4, data.PlaneArcanus).Units()
		want := 2
		if occupied {
			want = 0
		}
		if len(raised) != want || len(fresh) != 1+want || human.UnitCount() != 0 || defender.UnitCount() != 0 {
			t.Fatal(occupied, len(raised), len(fresh), human.UnitCount(), defender.UnitCount())
		}
		if fresh[0].GetDamage() != 0 || fresh[0].IsUndead() || fresh[0].GetName() != units.Wraith.Name {
			t.Fatal("original guard changed or not healed")
		}
		for _, u := range fresh[1:] {
			if !u.IsUndead() || u.GetName() != units.HighMenSpearmen.Name || u.GetHealth() <= 0 {
				t.Fatal("lost raised defenders", u.GetName())
			}
		}
	}
}

func TestRoomForRuinsCountsBothTowerEntrances(t *testing.T) {
	m, _, _ := raidWorld()
	add := func(world *maplib.Map, i int, kind maplib.EncounterType) {
		world.ExtraMap[image.Pt(i%14, i/14)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: kind}}
	}
	for i := range 6 {
		add(m.ArcanusMap, i, maplib.EncounterTypePlaneTower)
		add(m.MyrrorMap, i, maplib.EncounterTypePlaneTower)
	}
	for i := 6; i < 95; i++ {
		add(m.ArcanusMap, i, maplib.EncounterTypeRuins)
	}
	if m.ruinsSlot() != maplib.EncounterSlots {
		t.Fatal("last slot unavailable")
	}
	add(m.MyrrorMap, 6, maplib.EncounterTypeRuins)
	if m.ruinsSlot() != 0 {
		t.Fatal("tower twin did not take its own record")
	}
}

func TestEncounterDeploysOneStackInGuardOrder(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, first := range []int{6, 9, 12} {
			e := &maplib.ExtraEncounter{}
			for range first {
				e.Units = append(e.Units, units.Wraith)
			}
			for range 5 {
				e.Units = append(e.Units, units.OrcSpearmen)
			}
			band := encounterGuards(e, 5, 4, plane).Units()
			if len(band) != data.MaxUnitsInStack || len(e.Units) != first+5 {
				t.Fatalf("%v with %d first guards deployed %d of %d", plane, first, len(band), len(e.Units))
			}
			for i, u := range band {
				want := units.Wraith
				if i >= first {
					want = units.OrcSpearmen
				}
				if !want.Equals(u.GetRawUnit()) || u.IsUndead() != (i >= first) {
					t.Fatalf("guard %d was %s, undead %v", i, u.GetName(), u.IsUndead())
				}
			}
		}
	}
}
