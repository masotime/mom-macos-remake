package ai

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestFieldRating(t *testing.T) {
	for n := 1; n <= 40; n++ {
		if enoughForce(n*3, n*4) || !enoughForce(n*3+1, n*4) {
			t.Fatal("strict cutoff", n)
		}
	}
	u := units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus)
	raw := combat.FieldStrength(u)
	if raw%10 == 0 || fieldRating([]units.StackUnit{u, u, u, u, u, u, u, u, u}) != 9*(raw/10) {
		t.Fatal("rating roundoff", raw)
	}
	e := &maplib.ExtraEncounter{Units: []units.Unit{u.GetRawUnit(), u.GetRawUnit()}}
	if defenderRating(e) != 2*(raw/10) {
		t.Fatal("duplicated guard count", defenderRating(e))
	}
	m := &maplib.Map{Map: terrain.MakeMap(40, 60)}
	target := fieldTarget{value: 50, point: image.Pt(0, 5)}
	if target.weight(m, image.Pt(59, 5)) != 12 || target.weight(m, image.Pt(30, 5)) != 1 {
		t.Fatal("wrap, floor or distance")
	}
}

func TestTowerDestinationUsesFarIslandPlan(t *testing.T) {
	for _, dst := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		p, other := testPlayer(), testPlayer()
		other.Wizard.Banner = data.BannerBrown
		rival := testCity("Nearby", 2, 1)
		rival.Plane = dst
		other.AddCity(rival)
		ours := testCity("Far shore", 3, 1)
		ours.Plane = dst
		p.AddCity(ours)
		b := &landBalance{settled: true, size: 10, ownCost: 101, foreignCost: 10, hasTargets: true}
		f := fieldPlan{p: p, land: continents{}}
		for x := 1; x <= b.size; x++ {
			f.land[square(image.Pt(x, 1), dst)] = b
		}
		worth := func() bool { return f.towerDestination(image.Pt(1, 1), dst, []*player.Player{other}) }
		if worth() {
			t.Errorf("dominant on ten squares, destination %v", dst)
		}
		b.ownCost--
		if !worth() {
			t.Error("exactly ten to one is still contested")
		}
		b.ownCost++
		b.size++
		f.land[square(image.Pt(11, 1), dst)] = b
		if !worth() {
			t.Error("eleven squares are enough for reinforcements")
		}
		delete(p.Cities, ours.GetPlanePoint())
		delete(other.Cities, rival.GetPlanePoint())
		b.settled = false
		if worth() {
			t.Error("size alone cannot justify an unsettled objective")
		}
		b.hasTargets = false
		if worth() != (dst == data.PlaneArcanus) {
			t.Error("only Arcanus has already finished its search")
		}
	}
}
