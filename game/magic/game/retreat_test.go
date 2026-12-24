package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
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
	m.completeRetreat(p, s, moves)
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

func TestDefendingPassengerCanReachShore(t *testing.T) {
	m, p, _ := raidWorld()
	ship := armyMember(p, units.Trireme, 5)
	passenger := armyMember(p, units.OrcSpearmen, 5)
	s := p.FindStackByUnit(ship)
	ship.AdjustHealth(-ship.GetHealth())
	m.ArcanusMap.Map.Terrain[5][4] = 0
	m.ArcanusMap.Map.Terrain[4][3] = 0
	moves, lost := m.planRetreat(p, s, nil)
	if lost != 0 || len(moves) != 1 || moves[0].unit != passenger || moves[0].to != image.Pt(5, 3) {
		t.Fatalf("defender should skip open water and flee onto land: %v lost %d", moves, lost)
	}
	m.completeRetreat(p, s, moves)
	if passenger.GetHealth() <= 0 || passenger.GetY() != 3 {
		t.Fatal("passenger drowned before reaching shore")
	}
}

func TestRetreatBerths(t *testing.T) {
	for _, wind := range []bool{false, true} {
		m, p, _ := raidWorld()
		sail := armyMember(p, units.Trireme, 5)
		p.AddHero(hero.MakeHeroSimple(hero.HeroBrax), 5, 4, m.Plane)
		armyMember(p, units.OrcSpearmen, 5)
		armyMember(p, units.OrcSwordsmen, 5)
		neighbor := armyMember(p, units.Trireme, 4)
		p.UpdateUnitLocation(neighbor, 4, 3, m.Plane)
		m.ArcanusMap.Map.Terrain[4][3] = 0
		if wind {
			neighbor.AddEnchantment(data.UnitEnchantmentWindWalking)
		}
		moves, lost := m.planRetreat(p, p.FindStackByUnit(sail), nil)
		if lost != 0 || len(moves) != 4 {
			t.Fatalf("retreat: %v lost %d", moves, lost)
		}
		aboard := 0
		for _, move := range moves {
			if move.to == image.Pt(4, 3) {
				aboard++
			}
		}
		// One fleeing Trireme and two berths, unless the waiting
		// fleet grants Wind Walking. The fourth unit can reach land.
		if wind && aboard != 4 || !wind && aboard != 3 {
			t.Fatalf("wind %v: %d at sea", wind, aboard)
		}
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
	withdrawAttackers(p, s, 2, 4, combat.CombatStateStalemate)
	if u.GetX() != 2 {
		t.Fatal("attacker still on occupied square")
	}
}

func TestDefenderOrdersAfterCombat(t *testing.T) {
	for _, human := range []bool{true, false} {
		m, p, _ := raidWorld()
		if human {
			p = m.Players[0]
		}
		guard := armyMember(p, units.OrcSpearmen, 5)
		cleric := armyMember(p, units.DarkElfPriests, 5)
		builder := armyMember(p, units.OrcEngineers, 5)
		held := armyMember(p, units.OrcSwordsmen, 5)
		guard.SetBusy(units.BusyStatusPatrol)
		cleric.SetBusy(units.BusyStatusPurify)
		cleric.SetWorkTurns(1)
		builder.SetBusy(units.BusyStatusBuildRoad)
		builder.SetWorkTurns(2)
		builder.SetBuildRoadPath([]image.Point{image.Pt(5, 5)})
		held.SetBusy(units.BusyStatusStasis)
		held.SetWorkTurns(1)
		s := p.FindStackByUnit(guard)
		battleArmy(p, s, combat.CombatLandscapeGrass)
		if !human && (guard.GetBusy() != units.BusyStatusNone || cleric.GetBusy() != units.BusyStatusNone || len(builder.GetBuildRoadPath()) != 0) {
			t.Error("computer defenders kept their orders at battle start")
		}
		if human && builder.WorkTurns() != 2 {
			t.Error("interrupted construction before losing ground")
		}
		moves, lost := m.planRetreat(p, s, nil)
		if lost != 0 || len(moves) != 4 {
			t.Fatal("unexpected losses", lost)
		}
		m.completeRetreat(p, s, moves)
		s = p.FindStackByUnit(guard)
		if human && (guard.GetBusy() != units.BusyStatusPatrol || s.IsActive(guard) || cleric.GetBusy() != units.BusyStatusPurify || cleric.WorkTurns() != 1) {
			t.Error("retreat cancelled patrol or purification")
		}
		if held.GetBusy() != units.BusyStatusStasis || held.WorkTurns() != 1 || s.IsActive(held) {
			t.Error("retreat released stasis")
		}
		if builder.GetBusy() != units.BusyStatusNone || builder.WorkTurns() != 0 || len(builder.GetBuildRoadPath()) != 0 {
			t.Error("retreat kept a road order")
		}
	}
}

func TestMarchAfterRetreat(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	u := armyMember(p, units.OrcSpearmen, 5)
	v := armyMember(p, units.OrcSwordsmen, 4)
	p.UpdateUnitLocation(v, 4, 3, m.Plane)
	s := p.FindStackByUnit(u)
	p.SelectedStack = s
	end := image.Pt(8, 4)
	s.CurrentPath = []image.Point{image.Pt(6, 4), image.Pt(7, 4), end}
	moves, lost := m.planRetreat(p, s, nil)
	if lost != 0 {
		t.Fatal(lost)
	}
	m.completeRetreat(p, s, moves)
	s = p.FindStackByUnit(u)
	if s.X() != 4 || s.Y() != 3 || p.SelectedStack != s || len(s.CurrentPath) == 0 || s.CurrentPath[len(s.CurrentPath)-1] != end || s.CurrentPath[0].X != 5 {
		t.Fatalf("did not replot from retreat point: %v", s.CurrentPath)
	}
	if p.FindStackByUnit(v) == s || len(p.FindStackByUnit(v).CurrentPath) > 0 {
		t.Error("standing guard adopted an unrelated route")
	}
}
