package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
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
