package main

import (
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestOpeningRecruitment(t *testing.T) {
	for _, race := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		garrison := startingUnits(race)
		first := "Spearmen"
		if race == data.RaceDwarf {
			first = "Swordsmen"
		}
		if len(garrison) != 2 || garrison[0].Race != race || garrison[1].Race != race || garrison[0].Name != first || garrison[1].Name != "Swordsmen" {
			t.Errorf("%v should start with %s then Swordsmen", race, first)
		}
	}
}

func TestNeutralRacePreference(t *testing.T) {
	for _, test := range []struct {
		plane                   data.Plane
		forest                  bool
		sides, choice, override int
		want                    data.Race
	}{
		{data.PlaneArcanus, true, 9, 3, 0, data.RaceHighElf},
		{data.PlaneArcanus, false, 9, 3, 0, data.RaceHighMen},
		{data.PlaneArcanus, true, 9, 3, 3, data.RaceOrc},
		{data.PlaneMyrror, false, 5, 4, 0, data.RaceTroll},
	} {
		calls := 0
		roll := func(n int) int {
			calls++
			if calls == 1 && n == test.sides {
				return test.choice
			}
			if calls == 2 && n == 4 {
				return test.override
			}
			t.Fatalf("unexpected neutral race draw %d from %d", calls, n)
			return 0
		}
		if got := neutralTownRace(test.plane, test.forest, data.RaceOrc, roll); got != test.want || calls != 2 {
			t.Errorf("%v forest=%v got %v after %d draws, want %v", test.plane, test.forest, got, calls, test.want)
		}
	}
}

func TestSettlementGeneration(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA for local terrain, building rules and naming")
	}
	cache := lbx.CacheFromPath(path)
	terrainFile, err := cache.GetLbxFile("terrain.lbx")
	if err != nil {
		t.Fatal(err)
	}
	td, err := terrain.ReadTerrainData(terrainFile)
	if err != nil {
		t.Fatal(err)
	}
	buildings, err := building.ReadBuildingInfo(cache)
	if err != nil {
		t.Fatal(err)
	}
	all, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	for size := range 3 {
		events := make(chan game.GameEvent, 100)
		settings := setup.NewGameSettings{Difficulty: data.DifficultyAverage, Magic: data.MagicSettingNormal, LandSize: size, Opponents: 3}
		model := game.MakeGameModel(td, settings, data.PlaneArcanus, events, nil, all, nil, buildings)
		g := &game.Game{Cache: cache, Model: model, Events: events}
		sites := campaignSites(g, nil)
		aa, ma := sites.area[0], sites.area[1]
		var capitals []image.Point
		for i, race := range []data.Race{data.RaceHighMen, data.RaceHalfling, data.RaceOrc, data.RaceLizard} {
			w := setup.WizardCustom{Base: data.WizardBase(i), Race: race, Banner: []data.BannerType{data.BannerBlue, data.BannerGreen, data.BannerYellow, data.BannerRed}[i]}
			w.AddMagicLevel(data.NatureMagic, 11)
			p := initializePlayer(g, w, i == 0, &sites)
			g.StartPlayerTurn(p)
			want := 150
			if i == 0 {
				want = 75
			}
			if p.Gold != want || p.Mana != 0 || p.RemainingCastingSkill != 22 || p.SelectedStack == nil || !p.SelectedStack.HasMoves() {
				t.Fatalf("before first move for %s: gold %d mana %d skill %d stack %p", race, p.Gold, p.Mana, p.RemainingCastingSkill, p.SelectedStack)
			}
			for u := range p.Units() {
				if u.GetExperience() != 0 {
					t.Fatal("free starting experience", u.GetName())
				}
				if u.GetRawUnit().Name == "Spearmen" && u.RecruitmentOrder() != 1 {
					t.Errorf("%v Spearmen recruited at %d", race, u.RecruitmentOrder())
				}
			}
			visible := 0
			for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
				for _, column := range p.GetFog(plane) {
					for _, state := range column {
						if state != data.FogTypeUnexplored {
							visible++
						}
					}
				}
			}
			if visible != 21 {
				t.Fatal("opening map visibility", visible)
			}
			c := p.FindFortressCity()
			if c == nil || c.Population != 4000 || !c.Buildings.Contains(building.BuildingSmithy) || len(p.Stacks) != 1 || p.Stacks[0].Size() != 2 {
				t.Fatal("starting city or army", size, race)
			}
			pt := image.Pt(c.X, c.Y)
			for _, other := range capitals {
				if model.ArcanusMap.WrapDistance(pt, other) < 10 {
					t.Fatalf("capital %v too close to %v", pt, other)
				}
			}
			if c.X < 3 || c.Y < 3 || model.ArcanusMap.GetEncounter(c.X, c.Y) != nil || model.ArcanusMap.GetTile(c.X, c.Y).Tile.IsWater() {
				t.Fatal("invalid capital", pt)
			}
			capitals = append(capitals, pt)
			if i == 0 {
				p.ExploreFogSquare(c.X+3, c.Y, 0, c.Plane)
				c.Buildings.Insert(building.BuildingCityWalls)
				p.UpdateFogVisibility()
				if !p.IsVisible(c.X+3, c.Y, c.Plane) || p.IsExplored(c.X-3, c.Y, c.Plane) {
					t.Error("walls must scout only known squares")
				}
				c.Buildings.Remove(building.BuildingCityWalls)
				u := p.Stacks[0].Units()[0]
				u.SetX(c.X + 3)
				p.ExploreFogSquare(c.X+5, c.Y, 0, c.Plane)
				u.SetBusy(units.BusyStatusPatrol)
				p.UpdateFogVisibility()
				if !p.IsVisible(c.X+5, c.Y, c.Plane) || p.IsExplored(c.X+5, c.Y+1, c.Plane) {
					t.Error("patrol must see known squares one tile farther")
				}
				u.SetBusy(units.BusyStatusNone)
				p.UpdateFogVisibility()
				if p.IsVisible(c.X+5, c.Y, c.Plane) {
					t.Error("patrol bonus stuck")
				}
				u.AddEnchantment(data.UnitEnchantmentWindWalking)
				p.UpdateFogVisibility()
				if !p.IsVisible(c.X+5, c.Y+1, c.Plane) {
					t.Error("wind walking did not extend sight")
				}
				u.SetX(c.X)
			}
		}
		neutral := initializeNeutralPlayer(g, aa, ma)
		for plane, towns := range neutralRoadEndpoints(neutral) {
			var last uint64
			for _, p := range towns {
				town := neutral.FindCity(p.X, p.Y, data.Plane(plane))
				if town == nil || town.Founded <= last {
					t.Fatalf("neutral road endpoints out of founding order on plane %d at %v", plane, p)
				}
				last = town.Founded
			}
		}
		guards := 0
		for _, town := range neutral.Cities {
			if town.Citizens() < 3 || town.Citizens() > 6 || !town.Buildings.Contains(building.BuildingBarracks) {
				t.Fatal("neutral town", town.Name, town.Citizens())
			}
			expected := 2 * (town.Citizens() / 4)
			if town.Race == data.RaceDarkElf {
				expected /= 2
			}
			n := 0
			if stack := neutral.FindStack(town.X, town.Y, town.Plane); stack != nil {
				n = stack.Size()
			}
			if n != expected {
				t.Fatalf("%s size %d, got %d defenders, expected %d", town.Race, town.Citizens(), n, expected)
			}
			guards += n
		}
		t.Logf("size %d capitals %v towns %d guards %d", size, capitals, len(neutral.Cities), guards)
	}
}
