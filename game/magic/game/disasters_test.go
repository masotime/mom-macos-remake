package game

import (
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestCallTheVoidOrder(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	c := p.GetCities()[0]
	c.Population = 3500
	c.Buildings.Insert(building.BuildingBarracks)
	drake := armyMember(p, units.GreatDrake, c.X)
	world := m.ArcanusMap
	world.Map.Terrain[4][2] = terrain.TileOcean.Index(world.Plane)
	draws := 0
	killed, _, lost := m.callTheVoid(c, p, func(n int) int {
		draws++
		switch {
		case draws <= 25:
			if n != 2 || drake.GetDamage() != 0 {
				t.Fatalf("terrain draw %d used d%d after %d damage", draws, n, drake.GetDamage())
			}
			if draws == 1 || draws == 2 || draws == 6 {
				return 0
			}
			return 1
		case draws <= 27:
			if n != 2 || drake.GetDamage() != 10 {
				t.Fatalf("population draw %d used d%d after %d damage", draws, n, drake.GetDamage())
			}
			return draws - 26
		default:
			if n != 100 {
				t.Fatalf("expected a building roll, got d%d", n)
			}
			return 49
		}
	})
	if world.HasCorruption(4, 2) || !world.HasCorruption(4, 3) || !world.HasCorruption(5, 2) || world.HasCorruption(4, 4) {
		t.Fatal("terrain must roll before checking water and sweep by column")
	}
	if draws != 28 || killed != 1 || c.Population != 2500 || len(lost) != 1 {
		t.Fatalf("%d draws, %d killed, %d people, lost %v", draws, killed, c.Population, lost)
	}
}

func TestGlobalLandAttempts(t *testing.T) {
	m, p, _ := raidWorld()
	world := m.ArcanusMap
	if vulnerableLand(world, 12, 2, p, true) || vulnerableLand(world, 2, 6, p, false) || !vulnerableLand(world, 11, 2, p, true) {
		t.Fatal("square ruling radius did not wrap at the seam")
	}
	m.Players[0].GetCities()[0].AddEnchantment(data.CityEnchantmentConsecration, data.BannerBlue)
	if !vulnerableLand(world, 6, 4, p, true) {
		t.Fatal("city wards incorrectly excluded enemy terrain")
	}
	for _, tile := range []terrain.Tile{terrain.TileRiver0001, terrain.TileNatureForest, terrain.TileVolcano, terrain.TileOcean} {
		world.Map.Terrain[6][4] = tile.Index(world.Plane)
		if vulnerableLand(world, 6, 4, p, true) || vulnerableLand(world, 6, 4, p, false) == tile.IsWater() {
			t.Errorf("wrong exclusions for %v", tile.TerrainType())
		}
	}
	world.Map.Terrain[6][4] = terrain.TileGrasslands1.Index(world.Plane)
	draws := 0
	m.spoilLand(p, false, func(n int) int {
		switch n {
		case 3:
			return 2
		case world.Width():
			draws++
			return draws + 2
		case world.Height():
			return 4
		}
		return 0
	})
	if draws != 6 || !world.HasCorruption(8, 4) || !world.HasCorruption(6, 4) {
		t.Fatalf("six valid hits, drew %d", draws)
	}
	draws = 0
	m.spoilLand(p, false, func(n int) int {
		if n == world.Width() {
			draws++
			return 6
		}
		if n == world.Height() {
			return 4
		}
		return 0
	})
	if draws != 200 {
		t.Fatalf("repeatedly hit the same tile %d times", draws)
	}
}

func TestGlobalEruptionsAndCooling(t *testing.T) {
	m, p, _ := raidWorld()
	w := m.MyrrorMap
	ts := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
	for i := range ts {
		ts[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
	}
	w.Data = terrain.MakeTerrainData(nil, ts)
	for _, col := range w.Map.Terrain {
		for y := range col {
			col[y] = terrain.TileGrasslands1.Index(w.Plane)
		}
	}
	x := 0
	m.spoilLand(p, true, func(n int) int {
		if n == w.Width() {
			x++
			return x
		}
		if n == w.Height() {
			return 4
		}
		if n == 2 {
			return 1
		}
		return 0
	})
	if len(w.GetCastedVolcanoes(p)) != 4 {
		t.Fatal("wrong number of owned volcanoes")
	}
	w.Map.Terrain[8][4] = terrain.TileVolcano.Index(w.Plane)
	m.coolVolcanoes(func(int) int { return 2 })
	if len(w.GetCastedVolcanoes(p)) != 4 {
		t.Fatal("third face cooled a volcano")
	}
	m.coolVolcanoes(func(int) int { return 1 })
	if len(w.GetCastedVolcanoes(p)) != 0 || w.GetTile(8, 4).Tile.TerrainType() != terrain.Mountain {
		t.Fatal("owned or unowned volcano failed to cool")
	}
}

func TestMeteorShelterAndImmunity(t *testing.T) {
	m, caster, _ := raidWorld()
	p := m.GetHumanPlayer()
	for _, x := range []int{7, 8} {
		c := city.MakeCity("Refuge", x, 4, data.RaceOrc, m.BuildingInfo, m.ArcanusMap, m, p)
		c.Outpost = true
		c.Population = 400
		p.AddCity(c)
	}
	armyMember(p, units.HighMenSpearmen, 7)
	armyMember(p, units.HighMenSpearmen, 8)
	immune := units.HighMenSpearmen
	immune.Abilities = []data.Ability{data.MakeAbility(data.AbilityRegeneration)}
	armyMember(p, immune, 9)
	armyMember(caster, immune, 10)
	g := Game{Model: m, Events: make(chan GameEvent, 10)}
	g.meteorStorm(caster, func(n int) int { return n - 1 })
	if len(p.Cities) != 1 || len(g.Events) != 1 {
		t.Fatal("outpost destruction or report")
	}
	if report := (<-g.Events).(*GameEventScroll); strings.Count(report.Text, "Refuge") != 2 {
		t.Fatal(report.Text)
	}
	if p.UnitCount() != 3 || caster.UnitCount() != 1 {
		t.Fatal("lost protected unit")
	}
	for u := range p.Units() {
		if u.GetDamage() != 0 {
			t.Fatal("hit garrison or regenerating unit")
		}
	}
}

func TestRiftReselectsLivingDefenders(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	c := p.GetCities()[0]
	c.AddEnchantment(data.CityEnchantmentChaosRift, data.BannerGreen)
	weak := units.HighMenSpearmen
	weak.Defense, weak.Count, weak.HitPoints = 0, 1, 1
	armyMember(p, weak, 6)
	immune := units.HighMenSpearmen
	immune.Abilities = []data.Ability{data.MakeAbility(data.AbilityMagicImmunity)}
	last := armyMember(p, immune, 6)
	g := Game{Model: m, Events: make(chan GameEvent, 10)}
	draws := 0
	var lost []string
	g.citySpellTurn(p, c, func(n int) int {
		if n == 100 {
			return 99
		}
		if n == 10 {
			return 9
		}
		draws++
		if draws > 1 && n != 1 {
			t.Fatal("selected a dead defender")
		}
		return 0
	}, &lost)
	if draws != 5 || p.UnitCount() != 1 || last.GetDamage() != 0 || len(lost) != 1 {
		t.Fatal("bolt count, survivor or loss report")
	}
}

func TestMeteorStormSinksOwnShip(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	m.ArcanusMap.Map.Terrain[2][4] = 0
	raw := units.Trireme
	raw.Defense, raw.HitPoints = 0, 1
	armyMember(p, raw, 2)
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 2, 4, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	h.AddEnchantment(data.UnitEnchantmentRighteousness)
	item := &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	h.Equipment[0] = item
	m.Events = make(chan GameEvent, 5)
	g := Game{Model: m, Events: m.Events}
	g.meteorStorm(p, func(n int) int { return n - 1 })
	if p.UnitCount() != 0 || h.Status != hero.StatusDead || h.Equipment[0] != nil || len(g.Events) != 2 {
		t.Fatal("lost ship, stranded hero or notices", p.UnitCount(), h.Status, len(g.Events))
	}
	if e, ok := (<-g.Events).(*GameEventVault); !ok || e.CreatedArtifact != item {
		t.Fatal("equipment recovery")
	}
}

func TestTownSpellScouting(t *testing.T) {
	for _, tc := range []struct {
		defend, visible bool
		want            string
	}{
		{true, false, "Ruler cast Call the Void on Town.\nThe city lost 2 units."},
		{false, true, "The city lost 1 unit."},
		{false, false, "No losses were observed.\nGarrison outside scouting range."},
	} {
		m, neutral, _ := raidWorld()
		g := &Game{Model: m, Events: make(chan GameEvent, 5)}
		caster, owner := m.GetHumanPlayer(), neutral
		if tc.defend {
			caster, owner = owner, caster
		}
		c := owner.GetCities()[0]
		c.Population = 1000
		caster.ExploreFogSquare(c.X, c.Y, 1, c.Plane)
		if tc.visible {
			caster.LiftFogSquare(c.X, c.Y, 1, c.Plane)
		}
		a := armyMember(owner, units.HighMenSpearmen, c.X)
		hidden := armyMember(owner, units.HighMenSpearmen, c.X)
		hidden.AddEnchantment(data.UnitEnchantmentInvisibility)
		owner.SplitStack(owner.FindStackByUnit(a), []units.StackUnit{a})
		g.strikeTown(caster, owner, c, spellbook.Spell{Name: "Call the Void", Magic: data.ChaosMagic})
		if len(g.Events) != 1 || owner.UnitCount() != 0 {
			t.Fatal("expected one report and both losses")
		}
		if msg, ok := (<-g.Events).(*GameEventScroll); !ok || msg.Text != tc.want || !strings.Contains(msg.Title, c.Name) {
			t.Fatalf("%+v: %#v", tc, msg)
		}
	}
}

func TestTownSpellNoObserver(t *testing.T) {
	g, _, rival, n := conquestFixture()
	c := conquestTown(n, 1, false)
	c.Population = 300
	c.Outpost = true
	g.strikeTown(rival, n, c, spellbook.Spell{Name: "Earthquake", Magic: data.NatureMagic})
	if n.OwnsCity(c) || len(g.Events) > 0 {
		t.Fatal("expected an unreported attack")
	}
}
