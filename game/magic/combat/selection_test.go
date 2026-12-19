package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestOverviewFollowsInvisibilityDetection(t *testing.T) {
	m, archer := movementField(units.HighMenBowmen)
	s := CombatScreen{Model: m}
	foes := m.DefendingArmy
	guard := foes.units[0]
	hidden := foes.AddUnit(units.MakeOverworldUnit(units.Nightblades, 1, 1, data.PlaneArcanus))
	hidden.Model, hidden.Team, hidden.X, hidden.Y = m, TeamDefender, 8, 8
	archer.AddEnchantment(data.UnitEnchantmentInvisibility)
	if got := s.overviewUnits(m.AttackingArmy); len(got) != 1 || got[0] != archer {
		t.Fatal("invisible ally missing from overview")
	}
	if got := s.overviewUnits(foes); len(got) != 1 || got[0] != guard || len(foes.units) != 2 {
		t.Fatal("hidden unit leaked or army changed")
	}
	hidden.X, hidden.Y = 6, 6
	if got := s.overviewUnits(foes); len(got) != 2 || got[1] != hidden {
		t.Fatal("adjacent enemy missing")
	}
	hidden.X, hidden.Y = 8, 8
	if len(s.overviewUnits(foes)) != 1 {
		t.Fatal("enemy stayed visible after separating")
	}
	seer := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(units.Skeleton, 1, 1, data.PlaneArcanus))
	seer.Team, seer.Model = TeamAttacker, m
	if len(s.overviewUnits(foes)) != 2 {
		t.Fatal("Illusions Immunity did not reveal enemy in overview")
	}
}

func TestRightClickOrders(t *testing.T) {
	m, first := movementField(units.HighMenBowmen)
	s := CombatScreen{Model: m}
	m.CurrentTurn, m.Turn = 3, TeamAttacker
	ally := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 1, data.PlaneArcanus))
	ally.Model, ally.Team, ally.MovesLeft = m, TeamAttacker, fraction.FromInt(1)
	ally.X, ally.Y = 4, 4
	m.setTileUnit(4, 4, ally)
	m.NextUnit()
	first.MovesLeft = fraction.Make(1, 2)
	if s.inspectOnRightClick(nil) || s.inspectOnRightClick(ally) || m.SelectedUnit != ally || !s.inspectOnRightClick(ally) {
		t.Fatal("first click should switch, second should inspect")
	}
	m.DoneTurn()
	if m.SelectedUnit != first || !first.MovesLeft.Equals(fraction.Make(1, 2)) || first.LastTurn == 3 ||
		!s.inspectOnRightClick(ally) || m.SelectedUnit != first || ally.orderHint() != "Done this turn" {
		t.Fatal("spent ally took orders or Wait spent the previous unit's moves")
	}
	ally.LastTurn = 2
	for _, disable := range []func(){
		func() { ally.WebHealth = 3 },
		func() { ally.Curses = []data.UnitEnchantment{data.UnitCurseBlackSleep} },
		func() { ally.ConfusionAction = ConfusionActionMoveRandomly },
		func() { ally.ConfusionAction = ConfusionActionDoNothing },
		func() { ally.MovesLeft = fraction.Zero() },
		func() { m.AttackingArmy.Auto = true },
		func() { m.Remote = &Remote{Attacker: true} },
		func() { s.ButtonsDisabled = true },
	} {
		disable()
		if !s.inspectOnRightClick(ally) || m.SelectedUnit != first || m.CurrentTurn != 3 || m.Turn != TeamAttacker {
			t.Fatal("forced orders or end of turn")
		}
		ally.WebHealth, ally.Curses, ally.ConfusionAction, ally.MovesLeft = 0, nil, ConfusionActionNone, fraction.FromInt(1)
		m.AttackingArmy.Auto, m.Remote, s.ButtonsDisabled = false, nil, false
	}
	foe := m.DefendingArmy.units[0]
	if !s.inspectOnRightClick(foe) || m.SelectedUnit != first {
		t.Fatal("visible enemy must remain inspectable")
	}
	foe.AddEnchantment(data.UnitEnchantmentInvisibility)
	if s.inspectOnRightClick(foe) {
		t.Fatal("card revealed an invisible enemy")
	}
	foe.ConfusionAction, foe.MovesLeft = ConfusionActionEnemyControl, fraction.FromInt(1)
	if s.inspectOnRightClick(foe) || m.SelectedUnit != foe {
		t.Fatal("orders must follow control, including visible borrowed units")
	}
}
