package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRetreatSquareScan(t *testing.T) {
	m, p, _ := raidWorld()
	u, v := armyMember(p, units.OrcSpearmen, 0), armyMember(p, units.OrcSwordsmen, 0)
	s := p.FindStackByUnit(u)
	p.SelectedStack = s
	for range 8 {
		w := armyMember(p, units.OrcSpearmen, 13)
		p.UpdateUnitLocation(w, 13, 3, m.Plane)
	}
	m.ArcanusMap.SetPlaneTower(0, 3)
	moves, lost := m.planRetreat(p, s, nil)
	if lost != 0 || len(moves) != 2 || moves[0].to != image.Pt(13, 3) || moves[1].to != image.Pt(1, 3) {
		t.Fatalf("wrapped retreat %v, %d", moves, lost)
	}
	completeRetreat(p, s, moves)
	if p.FindStackByUnit(u).Size() != 9 || p.SelectedStack != p.FindStackByUnit(u) || p.FindStackByUnit(v).Size() != 1 || !s.IsEmpty() || len(p.Stacks) != 2 {
		t.Fatal("bad stack merge")
	}
}

func TestRetreatShipsAndNoExit(t *testing.T) {
	m, p, _ := raidWorld()
	ship := armyMember(p, units.Trireme, 5)
	passenger := armyMember(p, units.OrcSpearmen, 5)
	s := p.FindStackByUnit(ship)
	m.ArcanusMap.Map.Terrain[6][3] = 0
	moves, lost := m.planRetreat(p, s, nil)
	if lost != 0 || len(moves) != 2 || moves[0].to != image.Pt(6, 3) || moves[1].to != moves[0].to {
		t.Fatalf("ship %v lost %d", moves, lost)
	}
	m.ArcanusMap.SetPlaneTower(6, 3)
	moves, lost = m.planRetreat(p, s, []units.StackUnit{passenger})
	if lost != 1 || len(moves) != 0 || ship.GetHealth() != 0 || passenger.GetHealth() == 0 {
		t.Fatal("trapped ship or recall")
	}
}

func TestWithdrawOnTimeout(t *testing.T) {
	_, p, _ := raidWorld()
	u := armyMember(p, units.OrcSpearmen, 3)
	s := p.FindStackByUnit(u)
	for _, state := range []combat.CombatState{combat.CombatStateAttackerWin, combat.CombatStateNoCombat, combat.CombatStateDefenderFlee} {
		withdrawAttackers(p, s, 2, 4, state)
		if u.GetX() != 3 {
			t.Fatal("left conquered tile")
		}
	}
	withdrawAttackers(p, s, 2, 4, combat.CombatStateDefenderWin)
	if u.GetX() != 2 {
		t.Fatal("attacker still on occupied square")
	}
}
