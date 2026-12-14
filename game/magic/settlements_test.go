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
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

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
		aa, ma := g.MakeCityValidArea(data.PlaneArcanus), g.MakeCityValidArea(data.PlaneMyrror)
		var capitals []image.Point
		for i, race := range []data.Race{data.RaceHighMen, data.RaceHalfling, data.RaceOrc, data.RaceLizard} {
			w := setup.WizardCustom{Base: data.WizardBase(i), Race: race, Banner: []data.BannerType{data.BannerBlue, data.BannerGreen, data.BannerYellow, data.BannerRed}[i]}
			w.AddMagicLevel(data.NatureMagic, 11)
			p := initializePlayer(g, w, i == 0, aa, ma)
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
		}
		neutral := initializeNeutralPlayer(g, aa, ma)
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
