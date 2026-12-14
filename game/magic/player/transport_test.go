package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestBoardingOnLastStep(t *testing.T) {
	makeUnit := func(u units.Unit) *units.OverworldUnit {
		return units.MakeOverworldUnitFromUnit(u, 4, 8, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})
	}
	ship, guard := makeUnit(units.Trireme), makeUnit(units.HighMenSpearmen)
	ship.SetMovesLeft(true, fraction.Make(1, 1))
	guard.SetMovesLeft(true, fraction.Zero())
	fleet := MakeUnitStackFromUnits([]units.StackUnit{ship, guard})
	fleet.DisableNonTransport()
	if fleet.GetRemainingMoves().ToFloat() != 1 || fleet.AnyOutOfMoves() {
		t.Fatal("passenger blocked the ship's remaining movement")
	}
	fleet.Move(-1, -1, fraction.Make(1, 1), func(x, y int) (int, int) { return x, y })
	if !fleet.AnyOutOfMoves() || !fleet.GetRemainingMoves().IsZero() ||
		ship.GetX() != 3 || ship.GetY() != 7 || guard.GetX() != 3 || guard.GetY() != 7 || !guard.GetMovesLeft(true).IsZero() {
		t.Fatal("ship and passenger must arrive together without extra moves")
	}

	ship.SetMovesLeft(true, fraction.Make(1, 1))
	fleet.SetActive(ship, false)
	fleet.SetActive(guard, true)
	if !fleet.AnyOutOfMoves() || !fleet.GetRemainingMoves().IsZero() {
		t.Fatal("an idle ship must not give a walker extra steps")
	}
	if !MakeUnitStackFromUnits([]units.StackUnit{guard, makeUnit(units.HighMenSpearmen)}).AnyOutOfMoves() {
		t.Fatal("an exhausted soldier still limits a land stack")
	}
}
