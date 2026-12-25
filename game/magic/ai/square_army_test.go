package ai

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestNoblesRetainBaseUpkeepForArmyDecisions(t *testing.T) {
	for _, kind := range []hero.HeroType{hero.HeroBShan, hero.HeroElana, hero.HeroSirHarold} {
		p := testPlayer()
		p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 0, 0, data.PlaneArcanus))
		h := hero.MakeHeroSimple(kind)
		p.AddUnit(h)
		if h.GetUpkeepGold() != 0 || UnitTarget(p, spellbook.Spell{Name: "Stone Skin"}) != h {
			t.Errorf("%v should outrank one-gold infantry for blessings while serving for free", kind)
		}
	}

	p := testPlayer()
	p.AddUnit(hero.MakeHeroSimple(hero.HeroElana))
	p.AddUnit(hero.MakeHeroSimple(hero.HeroSirHarold))
	land := continents{{}: {own: 20}}
	if cuts := trimForces(p, land, -10, 0, 0); len(cuts) != 1 {
		t.Errorf("one champion should cover a projected deficit of ten, got %d cuts", len(cuts))
	}
}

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
	if b.assets != 9 || b.opposing != want || want == defenderRating(guards) {
		t.Fatal(*b, want)
	}
}

func TestLandBalanceCombinesFriendlyTownsBeforeDivision(t *testing.T) {
	p := testPlayer()
	first := p.AddCity(testCity("West", 1, 1))
	second := p.AddCity(testCity("East", 3, 1))
	foreign := testCity("South", 2, 1)
	first.Population, second.Population, foreign.Population = 9000, 15000, 7000
	p.ArcanusFog[2][1] = data.FogTypeVisible
	m := &maplib.Map{Map: terrain.MakeMap(6, 6)}
	for x := 1; x <= 3; x++ {
		m.Map.Terrain[x][1] = terrain.TileGrasslands1.Index(data.PlaneArcanus)
	}
	w := armySurveyWorld{&stubAIServices{}, []*city.City{first, second, foreign}, m}
	for range 2 {
		b := surveyLand(p, w, data.MagicSettingNormal)[first.GetPlanePoint()]
		b.own, b.opposing = 41, 1
		if b.assets != 24 || b.margin() != 13 {
			t.Fatalf("assets %d, balance %d", b.assets, b.margin())
		}
		slices.Reverse(w.towns)
	}
}

func TestContestedGarrisonUsesLandmassCosts(t *testing.T) {
	p, other := testPlayer(), testPlayer()
	c := p.AddCity(testCity("Town", 1, 2))
	c.Population = 12000
	add := func(owner *player.Player, unit units.Unit, x int) {
		owner.AddUnit(units.MakeOverworldUnit(unit, x, 2, data.PlaneArcanus))
	}
	add(other, units.HighMenSpearmen, 2)
	other.AddCity(testCity("Enemy", 2, 2))
	add(p, units.HighMenSettlers, 3)
	for i := range 10 {
		add(p, units.HighMenSpearmen, 3+i/5)
	}
	check := func(want int) {
		t.Helper()
		land := continents{}
		b := new(landBalance)
		for x := 1; x <= 5; x++ {
			land[data.PlanePoint{X: x, Y: 2}] = b
		}
		land.countArmies(p, []*player.Player{other})
		e := expedition{fieldPlan: &fieldPlan{p: p, land: land}, landmass: b, towns: []*city.City{c}, m: &maplib.Map{Map: terrain.MakeMap(6, 6)}}
		posts := e.shortfalls()
		if len(posts) != 1 {
			t.Fatalf("got %d posts, expected one", len(posts))
		}
		if posts[0].shortage != want {
			t.Fatalf("garrison at %s wants %d, expected %d", c.Name, posts[0].shortage, want)
		}
	}
	check(5) // The unseen garrison cannot affect the HD plan.
	p.ArcanusFog[2][2] = data.FogTypeVisible
	check(6) // Exactly ten times the opposing cost, excluding the settler.
	c.Race = data.RaceDraconian
	check(5)
	c.Race = data.RaceHighMen
	add(p, units.OrcEngineers, 5)
	check(5) // More than ten times, including the engineer.
	c.AddBuilding(building.BuildingFortress)
	check(9)
}

type shiftWorld struct {
	*stubAIServices
	destination *maplib.Map
	town        *city.City
}

func (w shiftWorld) FindCity(x, y int, z data.Plane) (*city.City, *player.Player) {
	if c := w.town; c != nil && z == c.Plane && c.X == x && c.Y == y {
		return c, nil
	}
	return nil, nil
}

func (w shiftWorld) GetMap(z data.Plane) *maplib.Map {
	if z == data.PlaneMyrror {
		return w.destination
	}
	return nil
}

func shiftMap() shiftWorld {
	td := terrain.MakeTerrainData([]image.Image{nil, nil}, []terrain.TerrainTile{
		{TileIndex: 0, Tile: terrain.TileGrasslands1}, {TileIndex: 1, Tile: terrain.TileOcean},
	})
	return shiftWorld{&stubAIServices{}, &maplib.Map{Map: terrain.MakeMap(6, 6), Plane: data.PlaneMyrror, Data: td}, nil}
}

func TestPlaneShiftChoosesTheSquare(t *testing.T) {
	w := shiftMap()
	p := testPlayer()
	add := func(kind units.Unit) *player.UnitStack {
		return p.AddStack(player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(kind, 1, 2, data.PlaneArcanus)}))
	}
	add(units.HighMenSettlers)
	if ShiftTarget(p, w) != nil {
		t.Fatal("unescorted settler")
	}
	add(units.HighMenSwordsmen)
	if s := ShiftTarget(p, w); s == nil || s.X() != 1 || !p.OwnsStack(s) {
		t.Fatal("escort with separate orders missed")
	}
	w.town = testCity("Far", 1, 2)
	w.town.Plane = data.PlaneMyrror
	if ShiftTarget(p, w) != nil {
		t.Fatal("picked a landing town")
	}
	w.town = nil
	add(units.Trireme)
	if ShiftTarget(p, w) != nil {
		t.Fatal("separate ship would have landed on grass")
	}
	w.destination.Map.Terrain[1][2] = 1
	if ShiftTarget(p, w) == nil || len(p.Stacks) != 3 {
		t.Fatal("a fleet can cross to water without merging during planning")
	}
	p.AddCity(testCity("Home", 1, 2))
	if ShiftTarget(p, w) != nil {
		t.Fatal("picked a town")
	}
}
