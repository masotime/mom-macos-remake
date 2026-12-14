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

func transportParty(raw ...units.Unit) *UnitStack {
	var party []units.StackUnit
	for _, u := range raw {
		party = append(party, units.MakeOverworldUnitFromUnit(u, 4, 8, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{}))
	}
	return MakeUnitStackFromUnits(party)
}

func TestCarrierPaceAndPassengerMovement(t *testing.T) {
	for _, leader := range []units.Unit{units.Trireme, units.HighMenCavalry} {
		s := transportParty(units.HighMenSpearmen, leader)
		guard, carrier := s.units[0], s.units[1]
		if !carrier.IsTransport() {
			carrier.AddEnchantment(data.UnitEnchantmentWindWalking)
		}
		speed := carrier.GetMovementSpeed(true)
		if speed.ToFloat() <= 1 || !s.TravelSpeed().Equals(speed) {
			t.Fatalf("%s speed %v vs %v", leader.Name, s.TravelSpeed(), speed)
		}
		s.Move(1, 0, fraction.FromInt(1), func(x, y int) (int, int) { return x, y })
		if !guard.GetMovesLeft(true).IsZero() || s.AnyOutOfMoves() || !s.GetRemainingMoves().Equals(speed.Subtract(fraction.FromInt(1))) {
			t.Fatalf("%s did not carry the tired guard", leader.Name)
		}
		s.SetActive(carrier, false)
		if !s.AnyOutOfMoves() {
			t.Error("passenger was able to disembark without movement")
		}
	}
}

func TestBoardingAndPartialShipLoss(t *testing.T) {
	s := transportParty(units.Trireme, units.Trireme, units.HighMenSpearmen, units.HighMenSwordsmen)
	if !transportParty(units.OrcSpearmen).Travel().CanBoard(s.Travel()) ||
		transportParty(units.OrcSpearmen, units.OrcSpearmen).Travel().CanBoard(s.Travel()) {
		t.Fatal("two Triremes should admit three ordinary passengers in total")
	}
	s.AddUnit(transportParty(units.OrcSpearmen).units[0])
	if len(s.Stranded()) != 0 {
		t.Fatal("a full fleet dropped troops")
	}
	s.units[1].AdjustHealth(-s.units[1].GetHealth())
	if lost := s.Stranded(); len(lost) != 1 || lost[0] != s.units[4] {
		t.Fatalf("lost %v", lost)
	}
	s.units[0].AdjustHealth(-s.units[0].GetHealth())
	if len(s.Stranded()) != 3 {
		t.Fatal("an empty fleet kept troops afloat")
	}
	s.units[3].AddEnchantment(data.UnitEnchantmentWindWalking)
	if len(s.Stranded()) != 0 {
		t.Fatal("a Wind Walker should save the group")
	}
}

func TestFreeBerthsMatchBoarding(t *testing.T) {
	for _, tc := range []struct {
		fleet TravelMode
		free  int
	}{
		{transportParty(units.Galley).Travel(), 5},
		{transportParty(units.Trireme, units.Trireme, units.OrcSpearmen).Travel(), 2},
		{transportParty(units.Trireme, units.OrcSpearmen, units.OrcSpearmen).Travel(), 0},
		{TravelMode{Ships: 1, Capacity: 5, Riders: 3, Heroes: 3, Count: 4}, 5},
		{TravelMode{Ships: 1, Capacity: 5, Riders: 3, Heroes: 3, Count: 8}, 1},
		{TravelMode{Ships: 1, Capacity: 8, Count: 9}, 0},
	} {
		if got := tc.fleet.FreeBerths(); got != tc.free {
			t.Errorf("%+v has %d free, want %d", tc.fleet, got, tc.free)
		}
		for n := 1; n <= 9; n++ {
			if (TravelMode{Riders: n, Count: n}).CanBoard(tc.fleet) != (n <= tc.free) {
				t.Errorf("boarding %d into %+v disagrees with free berths", n, tc.fleet)
			}
		}
	}
}
