package ai

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestUnitEnchantCompanyOrders(t *testing.T) {
	p := testPlayer()
	add := func(x int, z data.Plane) units.StackUnit {
		return p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, x, 4, z))
	}
	a, m := data.PlaneArcanus, data.PlaneMyrror
	one := add(1, a)
	first := add(2, a)
	second := add(2, a)
	other := add(1, m)
	p.SplitStack(p.FindStackByUnit(first), []units.StackUnit{first})
	slices.Reverse(p.Stacks)
	s := spellbook.Spell{Name: "Holy Armor"}
	if got := UnitTarget(p, s); got != first {
		t.Fatal("two companies on one square should win, then choose older unit")
	}
	first.AddEnchantment(data.UnitEnchantmentHolyArmor)
	if got := UnitTarget(p, s); got != second {
		t.Fatal("skip duplicate within company")
	}
	home := testCity("Home", 2, 4)
	home.AddBuilding(building.BuildingFortress)
	p.AddCity(home)
	if got := UnitTarget(p, s); got != one {
		t.Fatal("prefer first recruited field square even when fortress is stronger")
	}
	one.AdjustHealth(-one.GetHealth() + 1)
	if got := UnitTarget(p, s); got != other {
		t.Fatal("wounded field army should lose tie")
	}
	p.AddCity(testCity("West", 1, 4))
	east := testCity("East", 1, 4)
	east.Plane = m
	p.AddCity(east)
	if got := UnitTarget(p, s); got != second {
		t.Fatal("fortress fallback must inspect every order")
	}
	home.RemoveBuilding(building.BuildingFortress)
	if got := UnitTarget(p, s); got != nil {
		t.Fatal("no fortress and no field target")
	}
}

func TestContinentSquareForces(t *testing.T) {
	p, other := testPlayer(), testPlayer()
	land := continents{}
	b := new(landBalance)
	for x := 1; x <= 5; x++ {
		land[data.PlanePoint{X: x, Y: 2, Plane: data.PlaneArcanus}] = b
		if x != 5 {
			p.ArcanusFog[x][2] = data.FogTypeVisible
		}
	}
	add := func(w *player.Player, raw units.Unit, x int) units.StackUnit {
		return w.AddUnit(units.MakeOverworldUnit(raw, x, 2, data.PlaneArcanus))
	}
	a := add(p, units.Catapult, 1)
	u := add(p, units.BarbarianSpearmen, 1)
	p.SplitStack(p.FindStackByUnit(a), []units.StackUnit{a})
	f := add(other, units.HighMenSwordsmen, 2)
	g := add(other, units.HighMenSwordsmen, 2)
	other.SplitStack(other.FindStackByUnit(f), []units.StackUnit{f})
	add(other, units.OrcEngineers, 3)
	add(other, units.OrcSettlers, 3)
	add(other, units.Trireme, 3)
	add(other, units.Colossus, 4)
	other.AddCity(testCity("Town", 4, 2))
	add(other, units.WarBear, 5)
	land.countArmies(p, []*player.Player{other})
	wantOwn := (combat.FieldStrength(a) + 2*combat.FieldStrength(u)/3) / 10
	wantEnemy := (combat.FieldStrength(f) + combat.FieldStrength(g)) / 10
	if b.own != wantOwn || b.opposing != wantEnemy {
		t.Fatal(*b, wantOwn, wantEnemy)
	}
}

type armySurveyWorld struct {
	*stubAIServices
	towns []*city.City
	m     *maplib.Map
}

func (w armySurveyWorld) AllCities() []*city.City { return w.towns }
func (w armySurveyWorld) GetMap(z data.Plane) *maplib.Map {
	if z == data.PlaneArcanus {
		return w.m
	}
	return nil
}

func TestSurveyLairAndLandValue(t *testing.T) {
	p := testPlayer()
	home := p.AddCity(testCity("Home", 1, 1))
	home.Population = 9000
	next := testCity("Next", 2, 1)
	m := &maplib.Map{Map: terrain.MakeMap(6, 6), ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile)}
	for x := 1; x <= 3; x++ {
		m.Map.Terrain[x][1] = terrain.TileGrasslands1.Index(data.PlaneArcanus)
	}
	guards := &maplib.ExtraEncounter{Type: maplib.EncounterTypeRuins, Units: []units.Unit{units.WarBear, units.WarBear, units.Sprites}}
	m.ExtraMap[image.Pt(3, 1)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: guards}
	w := armySurveyWorld{&stubAIServices{}, []*city.City{home, next}, m}
	b := surveyLand(p, w, data.MagicSetting(1))[home.GetPlanePoint()]
	if b == nil || b.assets != 9 || b.opposing != 0 {
		t.Fatalf("unknown town or guards %+v", b)
	}
	p.ArcanusFog[2][1] = data.FogTypeExplored
	p.ArcanusFog[3][1] = data.FogTypeVisible
	b = surveyLand(p, w, data.MagicSetting(1))[home.GetPlanePoint()]
	want := 2*(units.WarBear.StrategicCost()/10) + units.Sprites.StrategicCost()/10
	if b.assets != 0 || b.opposing != want || want == defenderRating(guards) {
		t.Fatal(*b, want)
	}
}
