package ai

import (
	"image"
	"math/rand/v2"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRaidStrength(t *testing.T) {
	for turn, want := range map[uint64]int{0: 0, 40: 0, 41: 20, 120: 20, 121: 60, 250: 60, 251: 120} {
		if got := raidExperience(turn); got != want {
			t.Errorf("turn %d = %d XP want %d", turn, got, want)
		}
	}
	if raidSize(9, 2, false, data.PlaneArcanus, 100) != 3 ||
		raidSize(9, 2, true, data.PlaneArcanus, 100) != 2 ||
		raidSize(9, 2, true, data.PlaneMyrror, 199) != 1 ||
		raidSize(9, 2, true, data.PlaneMyrror, 200) != 2 ||
		raidSize(9, 0, false, data.PlaneMyrror, 1) != 1 {
		t.Fatal("garrison scaling")
	}
	if targetScore(raidTarget{defenders: 4, human: true}, 3, 2) != 3 ||
		targetScore(raidTarget{defenders: 4, human: true}, 3, 4) != 13 {
		t.Fatal("average should not bias attacks toward the human")
	}
}

func TestMonsterBudget(t *testing.T) {
	rng := rand.New(rand.NewPCG(31, 131))
	for _, realm := range []data.MagicType{data.NatureMagic, data.ChaosMagic, data.DeathMagic, data.SorceryMagic} {
		for _, budget := range []int{0, 24, 50, 140, 999, 20000} {
			for range 40 {
				group := rampage(realm, budget, rng.IntN)
				spent := 0
				for _, u := range group {
					if u.Realm != realm || u.HasAbility(data.AbilityTransport) {
						t.Fatalf("invalid selection %v", u)
					}
					spent += u.StrategicCost()
				}
				if spent > budget || len(group) > 9 || budget >= 999 && len(group) == 0 || budget < 25 && len(group) > 0 {
					t.Fatalf("%s spending %d of %d on %d", realm, spent, budget, len(group))
				}
			}
		}
	}
}

func TestSpawnClock(t *testing.T) {
	counter := 0
	for i := 1; i <= 11; i++ {
		due := tickRaid(&counter, 30, 2, func(n int) int { return n - 1 })
		if due != (i == 10) {
			t.Errorf("spawn trigger at %d", i)
		}
	}
	if counter != 3 {
		t.Errorf("unexpected carry %d", counter)
	}
}

func TestRaidGoal(t *testing.T) {
	world := &maplib.Map{Map: terrain.MakeMap(40, 60)}
	stack := player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.Sprites, 0, 10, data.PlaneArcanus)})
	town := func(x, y, guards int) raidTarget {
		return raidTarget{town: &city.City{X: x, Y: y}, defenders: guards}
	}
	check := func(want raidTarget, targets ...raidTarget) {
		t.Helper()
		if got := raidGoal(world, stack, targets, 2); got != want.town {
			t.Errorf("got %p want %p (%d,%d)", got, want.town, want.town.X, want.town.Y)
		}
	}
	// (4,4) beats (5,0), and the seam counts for distance.
	diagonal, direct, across := town(4, 14, 0), town(5, 10, 0), town(59, 10, 0)
	check(diagonal, direct, diagonal)
	check(across, diagonal, across)
	far := town(1, 10, 4)
	check(direct, direct, far)
	otherPlane := town(2, 10, 0)
	otherPlane.town.Plane = data.PlaneMyrror
	field := []raidTarget{otherPlane}
	for x := 10; x < 39; x++ {
		field = append(field, town(x, 10, 3))
	}
	field = append(field, direct, across)
	check(direct, field...)
	stack.CurrentPath = []image.Point{image.Pt(59, 10)}
	check(across, field...)
	stack.CurrentPath = []image.Point{image.Pt(5, 10)}
	near := town(0, 11, 0)
	check(direct, direct, across)
	check(direct, far, near, direct)
	check(near, near, far, direct)
	check(across, across, diagonal) // the previous goal no longer exists
}

func TestMonsterRollsUseRosterNumbers(t *testing.T) {
	// A transport, an over-budget unit, a different realm and a valid
	// creature. A shortlist changes both the odds and the next die.
	candidates := []int{190, 196, 155, 197}
	rolls := 0
	group := rampage(data.SorceryMagic, 120, func(n int) int {
		if n != 47 || rolls >= len(candidates) {
			t.Fatalf("draw %d used d%d", rolls+1, n)
		}
		rolls++
		return candidates[rolls-1] - 151
	})
	if len(group) != 1 || group[0].GetId() != units.FromRoster(197).GetId() || rolls != 4 {
		t.Fatal("unexpected group or draws", len(group), rolls)
	}
	for _, budget := range []int{25, 2000} {
		rolls = 0
		group = rampage(data.ArcaneMagic, budget, func(int) int { rolls++; return 154 - 151 })
		if rolls != 2000 || len(group) != min(9, budget/30) {
			t.Fatal("attempt limit or party size", budget, rolls, len(group))
		}
	}
}

func TestMonsterSourceDraw(t *testing.T) {
	table := make([]maplib.EncounterRecord, maplib.EncounterSlots)
	point := data.PlanePoint{Plane: data.PlaneMyrror, X: 2, Y: 6}
	regions := map[data.PlanePoint]occupiedRegion{point: {settled: true}}
	for i, u := range []units.Unit{units.HeroBrax, units.Angel, units.WarBear, units.Hydra} {
		table[i+1] = maplib.EncounterRecord{Point: point, Site: &maplib.ExtraEncounter{Units: []units.Unit{u}}}
	}
	table[3].Point.X++
	index, planes := 0, 0
	got := monsterSource(table, regions, data.PlaneArcanus, func(n int) int {
		switch n {
		case 102:
			index++
			return index - 1
		case 3:
			planes++
			return (3 - planes) % 3
		default:
			t.Fatal("unexpected die", n)
			return 0
		}
	})
	if got != &table[4] || index != 5 || planes != 3 {
		t.Fatalf("chose %p after %d candidates and %d plane rolls", got, index, planes)
	}
	for _, success := range []int{999, 1000, 1001} {
		draws := 0
		got = monsterSource(table, regions, data.PlaneMyrror, func(n int) int {
			if n == 102 {
				draws++
				if draws == success {
					return 4
				}
			}
			return 0
		})
		if (got != nil) != (success < 1000) || draws != min(1000, success) {
			t.Fatal("last draw", success, draws, got)
		}
	}
	large := make([]maplib.EncounterRecord, 602)
	large[601] = table[4]
	if monsterSource(large, regions, data.PlaneMyrror, func(int) int { return 0 }) != &large[601] {
		t.Fatal("Studio lair inaccessible")
	}
}

type raidTownWorld struct {
	stubAIServices
	land  *maplib.Map
	towns []*city.City
}

func (w *raidTownWorld) AllCities() []*city.City { return w.towns }
func (w *raidTownWorld) GetMap(p data.Plane) *maplib.Map {
	if p == data.PlaneArcanus {
		return w.land
	}
	return nil
}

func TestRaidTownDraw(t *testing.T) {
	land := terrain.TileGrasslands1.Index(data.PlaneArcanus)
	tiles := &terrain.TerrainData{Tiles: make([]terrain.TerrainTile, land+1)}
	tiles.Tiles[land].Tile = terrain.TileGrasslands1
	w := &raidTownWorld{land: &maplib.Map{Map: terrain.MakeMap(6, 6), Data: tiles}}
	for _, col := range w.land.Map.Terrain {
		for y := range col {
			col[y] = land
		}
	}
	makePlayer := func(b data.BannerType) *player.Player {
		return player.MakePlayer(setup.WizardCustom{Banner: b}, false, 6, 6, nil, &player.NoGlobalEnchantments{})
	}
	enemy, self := makePlayer(data.BannerGreen), makePlayer(data.BannerBrown)
	w.enemies = []*player.Player{enemy}
	target := enemy.AddCity(city.MakeCity("Target", 0, 0, data.RaceOrc, nil, w.land, nil, enemy))
	home := self.AddCity(city.MakeCity("Band", 4, 4, data.RaceBarbarian, nil, w.land, nil, self))
	// The guard qualifies the town, but its type fails the later copy
	// cutoff. That still counts as a successful search.
	self.Stacks = []*player.UnitStack{player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.BarbarianSwordsmen, 4, 4, data.PlaneArcanus)})}
	for n := 2; n <= 100; n++ {
		w.towns = make([]*city.City, n)
		for i := range w.towns {
			w.towns[i] = target
		}
		for _, index := range []int{0, n / 2, n - 1} {
			w.towns[index] = home
			for _, hit := range []int{1, 2, 999, 1000, 1001} {
				search := RaidSchedule{Raiders: 29}
				draws, other := 0, 0
				search.advance(self, w, func(d int) int {
					if d == n {
						draws++
						if draws == hit {
							return index
						}
						return (index + 1) % n
					}
					if d != 1 {
						t.Fatal("unexpected die", d, n)
					}
					other++
					return 0
				})
				ticks, rolls := 0, 2
				if hit > 1000 {
					ticks, rolls = 15, 1
				}
				if search.Raiders != 0 || search.Monsters != ticks || draws != min(hit, 1000) || other != rolls || len(self.Stacks) != 1 {
					t.Fatalf("town %d of %d, hit %d: clocks %+v, %d town and %d other rolls", index, n, hit, search, draws, other)
				}
			}
			w.towns[index] = target
		}
	}
}
