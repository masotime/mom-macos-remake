package combat

import (
	"testing"

	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestTakeBackAuto(t *testing.T) {
	for _, defending := range []bool{false, true} {
		m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
		if defending {
			m.AttackingArmy.Player, m.DefendingArmy.Player = m.DefendingArmy.Player, m.AttackingArmy.Player
		}
		army := m.GetHumanArmy()
		army.Auto = true
		screen := CombatScreen{Model: m, UI: &uilib.UI{}}
		if screen.stopAuto(false, false) {
			t.Fatal("interrupted without input")
		}
		screen.ButtonsDisabled = true
		if screen.stopAuto(true, false) {
			t.Fatal("took spell-target click")
		}
		screen.ButtonsDisabled = false
		m.Remote = &Remote{}
		if screen.stopAuto(false, true) {
			t.Fatal("changed network control")
		}
		m.Remote = nil
		dialog := &uilib.UIElement{Layer: 1}
		screen.UI.SetElementsFromArray([]*uilib.UIElement{dialog})
		if screen.stopAuto(false, true) {
			t.Fatal("took modal escape")
		}
		screen.UI.RemoveElement(dialog)
		if !screen.stopAuto(false, true) || army.Auto || screen.stopAuto(true, false) {
			t.Fatal("Escape should stop once")
		}
		army.Auto = true
		if !screen.stopAuto(true, false) || army.Auto {
			t.Fatal("click should stop")
		}
	}

	m := strategicFixture(false, units.HighMenBowmen, units.HighMenSpearmen)
	m.DefendingArmy.Auto = true
	s := CombatScreen{Model: m, UI: &uilib.UI{}}
	if s.stopAuto(true, false) || !m.DefendingArmy.Auto {
		t.Fatal("interrupted a computer player")
	}
}

type takeBackOnHit struct {
	noopAIActions
	screen  *CombatScreen
	attacks int
}

func (a *takeBackOnHit) ExtraControl() bool { return false }
func (a *takeBackOnHit) SingleAuto() bool   { return false }
func (a *takeBackOnHit) MeleeAttack(u, _ *ArmyUnit) {
	a.attacks++
	u.MovesLeft = u.MovesLeft.Subtract(fraction.FromInt(1))
	a.screen.stopAuto(true, false)
}

func TestAutoDoesNotSpendRemainingMovesAfterTakingControl(t *testing.T) {
	m, u := movementField(units.HighMenSwordsmen)
	m.CurrentTurn = 1
	m.SelectedUnit = u
	m.DefendingArmy.units = nil
	fieldOpponent(m, units.HighMenSpearmen, 6, 5)
	m.AttackingArmy.Auto = true
	m.AttackingArmy.Casted = true
	a := &takeBackOnHit{screen: &CombatScreen{Model: m, UI: &uilib.UI{}}}
	m.Update(nil, a, false, 0, 0)
	if a.attacks != 1 || m.SelectedUnit != u || u.LastTurn == m.CurrentTurn || u.MovesLeft != fraction.FromInt(2) {
		t.Fatalf("after takeover: %d attacks, %v moves, last turn %d", a.attacks, u.MovesLeft, u.LastTurn)
	}
}

func TestCommandWindow(t *testing.T) {
	m := strategicFixture(true, units.Colossus, units.HighMenBowmen)
	s := CombatScreen{Model: m}
	p := m.AttackingArmy.Player
	m.SelectedUnit = m.DefendingArmy.GetUnits()[0]
	if s.canIssueCommand(p, false) || !s.canIssueCommand(p, true) {
		t.Fatal("opponent commands")
	}
	m.SelectedUnit = m.AttackingArmy.GetUnits()[0]
	if !s.canIssueCommand(p, false) {
		t.Fatal("own turn")
	}
	m.AttackingArmy.Auto = true
	if s.canIssueCommand(p, false) {
		t.Fatal("Auto running")
	}
	m.AttackingArmy.Auto = false
	s.ButtonsDisabled = true
	if s.canIssueCommand(p, false) || s.canIssueCommand(p, true) {
		t.Fatal("targeting")
	}
	s.ButtonsDisabled = false
	for _, result := range []CombatState{CombatStateAttackerWin, CombatStateDefenderWin, CombatStateStalemate, CombatStateDefenderFlee} {
		m.FinishState = result
		if s.canIssueCommand(p, false) || s.canIssueCommand(p, true) {
			t.Fatal(result)
		}
	}
}

func TestFieldResult(t *testing.T) {
	for state, want := range map[CombatState]string{
		CombatStateRunning:      "",
		CombatStateAttackerWin:  "Attackers won",
		CombatStateDefenderWin:  "Defenders won",
		CombatStateStalemate:    "Stalemate",
		CombatStateAttackerFlee: "Attackers retreated",
		CombatStateDefenderFlee: "Defenders retreated",
		CombatStateMutualLoss:   "Both armies lost",
	} {
		if got := fieldResult(state); got != want {
			t.Errorf("%v got %q, want %q", state, got, want)
		}
	}
}
