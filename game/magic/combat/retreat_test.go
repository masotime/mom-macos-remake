package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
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
