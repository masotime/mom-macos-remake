package game

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestTreatyStopsExistingOrders(t *testing.T) {
	human, ai := makeContactPlayers()
	model := &GameModel{Players: []*player.Player{human, ai}}
	human.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 2, data.PlaneArcanus))
	if model.protectedTarget(ai, 1, 2, data.PlaneArcanus) != nil {
		t.Fatal("no contact")
	}
	human.SignTreaty(ai, data.TreatyPact)
	if model.protectedTarget(ai, 1, 2, data.PlaneArcanus) != human || model.protectedTarget(ai, 1, 2, data.PlaneMyrror) != nil {
		t.Fatal("wrong plane or protected target")
	}
	human.BreakTreaty(ai)
	if model.protectedTarget(ai, 1, 2, data.PlaneArcanus) != nil {
		t.Fatal("still protected")
	}
}

func TestTreatyResetsOnlyRivalOrders(t *testing.T) {
	for _, status := range []data.TreatyType{data.TreatyPact, data.TreatyAlliance, data.TreatyNone} {
		human, ai := makeContactPlayers()
		march := pathfinding.Path{{2, 3}, {3, 3}}
		patrol := func(owner *player.Player) units.StackUnit {
			u := owner.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 3, data.PlaneArcanus))
			u.SetBusy(units.BusyStatusPatrol)
			owner.FindStackByUnit(u).CurrentPath = march
			return u
		}
		sentry, guard := patrol(human), patrol(ai)
		crew := ai.AddUnit(units.MakeOverworldUnit(units.OrcEngineers, 1, 3, data.PlaneArcanus))
		crew.SetBuildRoadPath(march)
		crew.SetBusy(units.BusyStatusBuildRoad)
		frozen := ai.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 2, data.PlaneMyrror))
		frozen.SetBusy(units.BusyStatusStasis)
		human.Human = false
		human.SignTreaty(ai, data.TreatyPact)
		if guard.GetBusy() != units.BusyStatusPatrol || len(ai.FindStackByUnit(guard).CurrentPath) != 2 {
			t.Fatal("computer-only diplomacy reset orders")
		}
		human.Human = true
		ai.SignTreaty(human, status)
		if sentry.GetBusy() != units.BusyStatusPatrol || len(human.FindStackByUnit(sentry).CurrentPath) != 2 {
			t.Fatal("lost the player's orders")
		}
		if guard.GetBusy() != units.BusyStatusNone || len(ai.FindStackByUnit(guard).CurrentPath) != 0 {
			t.Fatalf("%v left the computer escort on its old orders", status)
		}
		if crew.GetBusy() != units.BusyStatusBuildRoad || !slices.Equal(crew.GetBuildRoadPath(), march) || frozen.GetBusy() != units.BusyStatusStasis {
			t.Fatal("lost construction or removed stasis")
		}
	}
}

func TestConfirmedAttackEndsAgreementBeforeBattle(t *testing.T) {
	for _, tc := range []struct {
		treaty data.TreatyType
		hidden int
	}{{data.TreatyPact, 10}, {data.TreatyAlliance, 20}} {
		human, rival := makeContactPlayers()
		rival.Personality = player.Peaceful
		human.SignTreaty(rival, tc.treaty)
		ours, theirs := human.PlayerRelations[rival], rival.PlayerRelations[human]
		ours.VisibleRelation, theirs.VisibleRelation = 0, 0
		before := theirs.HiddenRelation
		model := GameModel{Players: []*player.Player{human, rival}}
		model.confirmedAttack(human, rival)
		if ours.Treaty != data.TreatyNone || theirs.Treaty != data.TreatyNone {
			t.Errorf("attack under %v immediately set %v/%v", tc.treaty, ours.Treaty, theirs.Treaty)
		}
		if !ours.PendingAction || ours.ActionStrength != -40 || ours.VisibleRelation != theirs.VisibleRelation || theirs.VisibleRelation > -41 || theirs.VisibleRelation < -60 {
			t.Errorf("wrong pre-battle reaction for %v: incident %d, relations %d/%d", tc.treaty, ours.ActionStrength, ours.VisibleRelation, theirs.VisibleRelation)
		}
		// Retail subtracts a negative penalty in the defender's ledger.
		if got := theirs.HiddenRelation - before; got != tc.hidden {
			t.Errorf("hidden adjustment %d, want %d", got, tc.hidden)
		}
	}
}

func TestConfirmedAttackDuringPeaceHasNoPactPenalty(t *testing.T) {
	human, rival := makeContactPlayers()
	human.SignTreaty(rival, data.TreatyNone)
	model := GameModel{Players: []*player.Player{human, rival}}
	r := human.PlayerRelations[rival]
	before, timer := r.VisibleRelation, r.PeaceCounter
	model.confirmedAttack(human, rival)
	if r.Treaty != data.TreatyNone || r.VisibleRelation != before || r.PeaceCounter != timer || r.PendingAction {
		t.Fatal("a peace timer alone is not a broken pact")
	}
}

func TestTreatyBreachAndCityCaptureAreSeparate(t *testing.T) {
	g, human, rival, _ := conquestFixture()
	conquestTown(rival, 0, true)
	town := conquestTown(rival, 3, false)
	human.SignTreaty(rival, data.TreatyPact)
	g.Model.confirmedAttack(human, rival)
	if human.PlayerRelations[rival].Treaty != data.TreatyNone {
		t.Fatal("pact breach skipped the battle outcome")
	}
	g.takeCity(human, rival, town, cityCaptured)
	if human.PlayerRelations[rival].Treaty != data.TreatyWar || rival.PlayerRelations[human].Treaty != data.TreatyWar {
		t.Fatal("taking a full city after a breach should cause war")
	}
}
