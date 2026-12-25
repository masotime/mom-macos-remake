package ai

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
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
		got := trimForces(p, b, g, f, m)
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
	if l := trimSpecialists(p, 200, b); !slices.Equal(l, []units.StackUnit{s}) {
		t.Fatal("turn 200", l)
	}
	if l := trimSpecialists(p, 201, b); !slices.Equal(l, []units.StackUnit{s, e}) {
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

func TestFortressGarrison(t *testing.T) {
	p := testPlayer()
	home := testCity("First", 3, 4)
	other := testCity("Second", 1, 4)
	home.Founded, other.Founded = 1, 2
	home.Population, other.Population = 1000, 13000
	// Put the oldest unit in its own group. It must still be the
	// first entry when tallying the special unit types.
	add := func(raw units.Unit, x int) units.StackUnit {
		return p.AddUnit(units.MakeOverworldUnit(raw, x, 4, data.PlaneArcanus))
	}
	catapult := add(units.Catapult, home.X)
	barbarian := add(units.BarbarianSpearmen, home.X)
	add(units.Trireme, home.X)
	add(units.OrcEngineers, home.X)
	add(units.OrcSettlers, home.X)
	p.SplitStack(p.FindStackByUnit(catapult), []units.StackUnit{catapult})
	if n, want := garrison(p, home), combat.FieldStrength(catapult)+2*combat.FieldStrength(barbarian)/3; n != want || n == 0 {
		t.Fatal("company order or noncombatant", n, want)
	}
	add(units.Catapult, other.X)
	add(units.BarbarianSpearmen, other.X)
	p.AddCity(other)
	p.AddCity(home)
	if dest := FortressDestination(p); dest != home {
		t.Fatal("tie should retain earlier town")
	}
	other.AddBuilding(building.BuildingFortress)
	if dest := FortressDestination(p); dest != nil {
		t.Fatal("no move on equal strength")
	}
	barbarian.AdjustHealth(1 - barbarian.GetHealth())
	if dest := FortressDestination(p); dest != nil {
		t.Fatal("move to a weaker garrison")
	}
	catapult.AdjustHealth(1 - catapult.GetHealth())
	other.RemoveBuilding(building.BuildingFortress)
	home.AddBuilding(building.BuildingFortress)
	dest, _ := FriendlyTown(p, nil, spellbook.Spell{Name: "Move Fortress"}, nil)
	if dest != other {
		t.Fatal("did not prefer undamaged company")
	}
}

func TestTownAssetsCountProjects(t *testing.T) {
	p := testPlayer()
	first := p.AddCity(testCity("Circle", 2, 1))
	second := p.AddCity(testCity("Port", 3, 1))
	first.Population, second.Population = 5000, 6000
	first.Buildings.Insert(building.BuildingSummoningCircle)
	// The 1.31 count comes from the construction list. The Circle is a
	// feature, so it cannot tip the choice toward the smaller town.
	best, _ := FriendlyTown(p, &stubAIServices{}, spellbook.Spell{Name: "Prosperity"}, nil)
	if best != second {
		t.Error("summoning circle changed the target for Prosperity")
	}
	first.Buildings.Insert(building.BuildingFortress)
	first.Buildings.Insert(building.BuildingBarracks)
	first.Buildings.Insert(building.BuildingArmory)
	first.Race = data.RaceDarkElf
	if got := townValue(first, 40); got != 10+4+40 {
		t.Fatalf("got %d, want 54 from double population, both training buildings and one fortress bonus", got)
	}
}
