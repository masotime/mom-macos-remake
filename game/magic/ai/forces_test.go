package ai

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestArmyCuts(t *testing.T) {
	p := &player.Player{}
	add := func(troop units.Unit, x int) units.StackUnit {
		u := units.MakeOverworldUnit(troop, x, 1, data.PlaneArcanus)
		p.AddUnit(u)
		return u
	}
	first := add(units.HighMenSpearmen, 0)
	spared := add(units.OrcSpearmen, 1)
	last := add(units.HighMenSpearmen, 0)
	offshore := add(units.HighMenSpearmen, 2)
	dragon := add(units.GreatDrake, 0)
	spirit := add(units.MagicSpirit, 1)
	b := continents{{X: 0, Y: 1}: {own: 60}, {X: 1, Y: 1}: {own: 15}}
	check := func(g, f, m int, want ...units.StackUnit) {
		t.Helper()
		got := trimForces(p, 30, b, g, f, m)
		if !slices.Equal(got, want) {
			t.Fatalf("with %d/%d/%d cuts %v, want %v", g, f, m, got, want)
		}
	}
	check(0, 0, 0)
	check(-1, -1, 0, first)
	check(0, -2, 0, first, last)
	check(0, -7, -1, first, last, spared, spirit)
	check(0, 0, -5, spirit, dragon)
	if p.UnitCount() != 6 || b.army(offshore) != nil {
		t.Fatal("projection changed ownership or included ocean")
	}
}

func TestSpecialistsPerLandmass(t *testing.T) {
	p := &player.Player{}
	add := func(kind units.Unit, x int, z data.Plane) units.StackUnit {
		u := units.MakeOverworldUnit(kind, x, 1, z)
		p.AddUnit(u)
		return u
	}
	b := continents{}
	a, m := new(landBalance), new(landBalance)
	for _, x := range []int{0, 1} {
		b[data.PlanePoint{X: x, Y: 1, Plane: data.PlaneArcanus}] = a
		b[data.PlanePoint{X: x, Y: 1, Plane: data.PlaneMyrror}] = m
		add(units.OrcSettlers, 0, data.Plane(x))
		add(units.OrcEngineers, 0, data.Plane(x))
	}
	s := add(units.OrcSettlers, 1, data.PlaneArcanus)
	e := add(units.OrcEngineers, 1, data.PlaneMyrror)
	if l := trimForces(p, 200, b, 0, 0, 0); !slices.Equal(l, []units.StackUnit{s}) {
		t.Fatal("turn 200", l)
	}
	if l := trimForces(p, 201, b, 0, 0, 0); !slices.Equal(l, []units.StackUnit{s, e}) {
		t.Fatal("turn 201", l)
	}
}

func TestContinentThreshold(t *testing.T) {
	for _, pair := range [][2]int{{-1, -1}, {0, 0}, {1, 0}, {25, 0}, {26, 1}} {
		b := landBalance{own: 100 + pair[0], opposing: 90, assets: 109}
		if b.margin() != pair[1] {
			t.Fatalf("margin %+v got %d", b, b.margin())
		}
	}
}
