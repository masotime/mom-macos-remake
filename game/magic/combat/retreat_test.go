package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"strings"
	"testing"
)

func TestFleeOdds(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.WarBear)
	soldier := m.AttackingArmy.units[0]
	h := m.AttackingArmy.AddUnit(hero.MakeHeroSimple(hero.HeroTorin))
	h.Model = m
	for u, want := range map[*ArmyUnit]int{soldier: 2, h: 3} {
		survivors := 0
		for k := range 4 {
			roll := func(n int) int { return k % n }
			if canEscape(u, false, roll) {
				survivors++
			}
			if !canEscape(u, true, roll) {
				t.Fatal("protected escape failed")
			}
		}
		if survivors != want {
			t.Errorf("survived %d/4", survivors)
		}
	}
	for _, curse := range []data.UnitEnchantment{data.UnitCurseBlackSleep, data.UnitCurseConfusion, data.UnitCurseWeb} {
		m.ApplyCurse(soldier, curse)
		if canEscape(soldier, true, nil) {
			t.Errorf("escaped %v", curse)
		}
		soldier.RemoveCurse(curse)
	}
}

func TestRetreatPolicyAndTimeLimit(t *testing.T) {
	d := data.DifficultyAverage
	m := strategicFixture(true, units.GreatDrake, units.HighMenSettlers)
	m.CampaignDifficulty = &d
	m.CurrentTurn = MAX_TURNS
	if m.FinalState() != CombatStateRunning {
		t.Fatal("neutral fled or lost last round")
	}
	m.CurrentTurn++
	state := m.FinalState()
	if state != CombatStateStalemate || m.FinishState != state || state.String() != "Stalemate" {
		t.Fatalf("timeout = %v, finish = %v", state, m.FinishState)
	}
	for _, team := range []Team{TeamDefender, TeamAttacker} {
		if state.IsWinner(team) || state.ResultFor(team) != CombatEndScreenResultStalemate || state.HoldsField(team) != (team == TeamDefender) {
			t.Fatalf("wrong outcome for %v", team)
		}
	}
	if m.AttackingArmy.units[0].GetHealth() <= 0 || m.DiedWhileFleeing != 0 || m.DefeatedAttackers != 0 || m.DefeatedDefenders != 0 {
		t.Fatal("timeout inflicted losses")
	}
	m = strategicFixture(true, units.GreatDrake, units.HighMenSettlers)
	m.DefendingArmy.Player.GetWizard().Banner = data.BannerRed
	m.CampaignDifficulty = &d
	m.CurrentTurn = 1
	m.checkRetreat()
	if m.DefendingArmy.Fled {
		t.Fatal("premature retreat")
	}
	m.CurrentTurn = 2
	m.checkRetreat()
	if !m.DefendingArmy.Fled {
		t.Fatal("outmatched workers stood their ground")
	}
	m = strategicFixture(true, units.GreatDrake, units.HighMenSpearmen)
	m.DefendingArmy.Player.GetWizard().Banner = data.BannerRed
	m.CampaignDifficulty = &d
	m.CurrentTurn = 2
	m.checkRetreat()
	if m.DefendingArmy.Fled {
		t.Fatal("ordinary garrison fled")
	}
}

func TestTerminalScreenClearsTarget(t *testing.T) {
	for _, want := range []CombatState{CombatStateAttackerWin, CombatStateDefenderWin, CombatStateStalemate} {
		m := strategicFixture(true, units.HighMenSpearmen, units.WarBear)
		m.CurrentTurn = MAX_TURNS + 1
		m.HighlightedUnit = m.DefendingArmy.units[0]
		screen := &CombatScreen{Model: m, MouseState: CombatCast, ExtraHighlightedUnit: m.AttackingArmy.units[0]}
		// A kill in the last exchange still decides the outcome.
		switch want {
		case CombatStateAttackerWin:
			m.DefendingArmy.KillUnit(m.HighlightedUnit)
		case CombatStateDefenderWin:
			m.AttackingArmy.KillUnit(screen.ExtraHighlightedUnit)
		}
		if got := screen.Update(nil); got != want || m.FinishState != want {
			t.Fatalf("expected %v, got %v", want, got)
		}
		if m.HighlightedUnit != nil || screen.ExtraHighlightedUnit != nil || screen.MouseState != CombatClickHud {
			t.Fatalf("stale selection behind %v", want)
		}
	}
}

func TestRetreatPrompt(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.WarBear)
	d := data.DifficultyAverage
	m.CampaignDifficulty = &d
	army := m.AttackingArmy
	u := army.units[0]
	h := army.AddUnit(hero.MakeHeroSimple(hero.HeroTorin))
	h.Model = m
	msg := m.retreatPrompt(army)
	if !strings.Contains(msg, "25%") || !strings.Contains(msg, "50%") || strings.Contains(msg, "nearby") {
		t.Fatal(msg)
	}
	if msg := m.retreatPrompt(m.DefendingArmy); !strings.Contains(msg, "nearby") || strings.Contains(msg, "25%") {
		t.Fatal(msg)
	}
	m.ApplyCurse(u, data.UnitCurseWeb)
	msg = m.retreatPrompt(army)
	if !strings.Contains(msg, u.Unit.GetName()) || !strings.Contains(msg, "25%") || strings.Contains(msg, "50%") {
		t.Fatal(msg)
	}
	d = data.DifficultyEasy
	msg = m.retreatPrompt(army)
	if !strings.Contains(msg, "will die") || !strings.Contains(msg, "prevents random") || strings.Contains(msg, "%") {
		t.Fatal(msg)
	}
	m.ApplyCurse(h, data.UnitCurseBlackSleep)
	msg = m.retreatPrompt(army)
	if !strings.Contains(msg, "2 trapped") || strings.Contains(msg, "random") || army.Fled || m.DiedWhileFleeing != 0 {
		t.Fatal(msg)
	}
}

func TestWithdrawalReportsBothPerspectives(t *testing.T) {
	for _, tc := range []struct {
		outcome    CombatState
		winner     Team
		loser      Team
		withdrawal bool
	}{
		{CombatStateAttackerFlee, TeamDefender, TeamAttacker, true},
		{CombatStateDefenderFlee, TeamAttacker, TeamDefender, true},
		{CombatStateAttackerWin, TeamAttacker, TeamDefender, false},
		{CombatStateDefenderWin, TeamDefender, TeamAttacker, false},
	} {
		won, lost := CombatEndScreenResultWin, CombatEndScreenResultLose
		if tc.withdrawal {
			won, lost = CombatEndScreenResultEnemyRetreat, CombatEndScreenResultRetreat
		}
		if tc.outcome.ResultFor(tc.winner) != won || tc.outcome.ResultFor(tc.loser) != lost ||
			!tc.outcome.IsWinner(tc.winner) || tc.outcome.HoldsField(tc.loser) {
			t.Fatalf("%v, winner sees %v, loser sees %v", tc.outcome, tc.outcome.ResultFor(tc.winner), tc.outcome.ResultFor(tc.loser))
		}
	}
}
