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
