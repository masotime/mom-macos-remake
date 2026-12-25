package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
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

func TestSeeingAnEnemyAndShootingThroughDarkness(t *testing.T) {
	for _, immune := range []bool{false, true} {
		bow := units.HighMenBowmen
		if immune {
			bow.Abilities = []data.Ability{data.MakeAbility(data.AbilityIllusionsImmunity)}
		}
		m, shooter := movementField(bow)
		shooter.RangedAttacks = shooter.Unit.GetRangedAttacks()
		enemy := m.DefendingArmy.units[0]
		enemy.X, enemy.Y = 10, 10
		enemy.AddEnchantment(data.UnitEnchantmentInvisibility)
		scout := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus))
		scout.Model, scout.Team, scout.X, scout.Y = m, TeamAttacker, 9, 9
		if !m.AttackingArmy.sees(enemy) || m.canRangeAttack(shooter, enemy) != immune {
			t.Fatalf("adjacent scout should only reveal the target, shooter immune %t", immune)
		}
		m.GetTile(10, 10).InsideDarkness = true
		if m.canRangeAttack(shooter, enemy) {
			t.Fatal("Wall of Darkness requires True Sight even with Illusions Immunity")
		}
		shooter.AddEnchantment(data.UnitEnchantmentTrueSight)
		if !m.canRangeAttack(shooter, enemy) {
			t.Fatal("True Sight should overcome both concealments")
		}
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

func TestNearestAfterWaitAndDone(t *testing.T) {
	m, first := movementField(units.HighMenSpearmen)
	m.CurrentTurn, m.Turn = 1, TeamAttacker
	add := func(x, y int) *ArmyUnit {
		u := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 1, data.PlaneArcanus))
		u.Model, u.Team, u.X, u.Y, u.MovesLeft = m, TeamAttacker, x, y, fraction.FromInt(1)
		m.setTileUnit(x, y, u)
		return u
	}
	far, near, tied := add(10, 12), add(6, 6), add(5, 6)
	m.NextUnit()
	if m.SelectedUnit != first {
		t.Fatal("expected first company")
	}
	m.waitUnit()
	if m.SelectedUnit != near {
		t.Fatal("take the first deployment slot at the nearest distance, including diagonals")
	}
	m.DoneTurn()
	if m.SelectedUnit != tied {
		t.Fatal("completed company or previously waiting neighbor got another turn")
	}
	m.waitUnit()
	if m.SelectedUnit != far {
		t.Fatal("a waiting company took priority over an available one")
	}
	m.DoneTurn()
	if m.SelectedUnit != tied || !first.MovesLeft.Equals(fraction.FromInt(3)) {
		t.Fatal("return to the nearest waiting company with moves intact")
	}
	m.waitUnit()
	if m.SelectedUnit != first {
		t.Fatal("wait flags did not reset together")
	}
}

func TestRightClickSkipsNoOne(t *testing.T) {
	m := planningField(spellbook.Spells{})
	m.AttackingArmy.Player.(*playerlib.Player).Human = true
	m.Turn, m.CurrentTurn = TeamAttacker, 3
	first, near, far := m.AttackingArmy.units[0], m.AttackingArmy.units[1], m.AttackingArmy.units[2]
	first.X, near.X, far.X = 13, 6, 5
	first.Y, near.Y, far.Y = 10, 10, 10
	m.SelectedUnit = first
	screen := CombatScreen{Model: m}
	if screen.inspectOnRightClick(far) || m.SelectedUnit != far {
		t.Fatal("right click did not directly select the requested company")
	}
	m.DoneTurn()
	if m.SelectedUnit != near {
		t.Fatal("switching directly should leave every other company ready")
	}
}
