package main

import (
	"bytes"
	"compress/gzip"
	"image"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/game"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/serialize"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestMapCapitalSites(t *testing.T) {
	tiles := make([]terrain.TerrainTile, terrain.MyrrorStart*2)
	for i := range tiles {
		tiles[i] = terrain.TerrainTile{TileIndex: i, Tile: terrain.GetTile(i)}
	}
	d := maplib.BlankDraft(terrain.MakeTerrainData(nil, tiles), true)
	g := &game.Game{Model: &game.GameModel{ArcanusMap: d.Maps[0], MyrrorMap: d.Maps[1]}}
	main := setup.WizardCustom{}
	other := setup.WizardCustom{Retorts: []data.Retort{data.RetortMyrran}}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if _, _, ok := g.FindValidCityLocation(plane); ok {
			t.Fatal("land in a blank ocean")
		}
		if _, _, ok := g.FindValidCityLocationOnShore(plane); ok {
			t.Fatal("shore in a blank ocean")
		}
		// Only two open squares. One is marked, the other will require
		// the crowded-map fallback. There is also land with a mine.
		for _, x := range []int{5, 6, 7} {
			d.Maps[plane].Map.Terrain[x][12] = terrain.TileGrasslands1.Index(plane)
		}
		d.Maps[plane].SetBonus(7, 12, data.BonusCoal)
		d.Starts[plane] = []image.Point{image.Pt(5, 12)}
	}
	w := d.Snapshot()
	sites := campaignSites(g, w)
	if err := sites.checkRoster(main, []setup.WizardCustom{main, other, other}); err != nil {
		t.Fatal(err)
	}
	if err := sites.checkRoster(main, []setup.WizardCustom{main, main}); err == nil || !strings.Contains(err.Error(), "Arcanus") {
		t.Fatal(err)
	}
	if err := sites.checkRoster(other, []setup.WizardCustom{other, other}); err == nil || !strings.Contains(err.Error(), "Myrror") {
		t.Fatal(err)
	}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, x := range []int{5, 6} {
			p := image.Pt(sites.choose(g, plane))
			if p != image.Pt(x, 12) {
				t.Fatalf("capital on %v at %v, want %d,12", plane, p, x)
			}
			sites.area[plane][p] = false
		}
	}
}

func mapTestGame(t *testing.T) *MagicGame {
	t.Helper()
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to exercise campaign creation and saves")
	}
	old := scale.HD
	scale.HD = true
	t.Cleanup(func() { scale.HD = old })
	cache := lbx.CacheFromPath(path)
	m := music.MakeMusic(cache)
	m.Enabled = false
	t.Cleanup(m.Stop)
	return &MagicGame{Cache: cache, Music: m, Settings: settings.MakeSettings(cache), Config: GameConfig{Raiders: true}}
}

func reloadTestGame(t *testing.T, g *game.Game) *game.Game {
	t.Helper()
	var buf bytes.Buffer
	compressed := gzip.NewWriter(&buf)
	saver := game.GameSaver{Game: g}
	if err := saver.Save(compressed, "Studio round trip"); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	var raw game.SerializedGame
	if err := serialize.Decode(&buf, &raw); err != nil {
		t.Fatal(err)
	}
	loaded := game.MakeGameFromSerialized(g.Cache, g.Music, settings.MakeSettings(g.Cache), &raw)
	if loaded == nil {
		t.Fatal("could not reload the new campaign")
	}
	return loaded
}

func TestMapStudioCampaign(t *testing.T) {
	magic := mapTestGame(t)
	td, err := terrain.ReadCampaignTerrain(magic.Cache)
	if err != nil {
		t.Fatal(err)
	}
	options := setup.NewGameSettings{Difficulty: data.DifficultyHard, Magic: data.MagicSettingNormal, LandSize: 2, Opponents: 4}
	wizard := setup.WizardCustom{Name: "Sol", Base: data.WizardMerlin, Race: data.RaceHighMen, Banner: data.BannerBlue}
	wizard.AddMagicLevel(data.LifeMagic, 11)
	if g, err := initializeCampaign(magic, options, wizard, maplib.BlankDraft(td, true).Snapshot()); g != nil || err == nil {
		t.Fatal("started on a plane with no land")
	}
	for _, count := range []int{5, 1, 0} {
		d := maplib.BlankDraft(td, false)
		points := []image.Point{{6, 8}, {24, 7}, {44, 15}, {19, 31}, {43, 33}}
		for i := range d.Maps {
			d.Starts[i] = slices.Clone(points[:count])
			paint := func(p image.Point, b maplib.MapBrush) {
				t.Helper()
				if ok, err := d.Paint(data.Plane(i), p, b); !ok || err != nil {
					t.Fatal(p, err)
				}
			}
			paint(image.Pt(16, 11), maplib.MapBrush{Ground: terrain.Mountain})
			paint(image.Pt(16, 11), maplib.MapBrush{Layer: maplib.PaintResource, Bonus: data.BonusCoal})
			paint(image.Pt(13, 14), maplib.MapBrush{Layer: maplib.PaintSite, Site: maplib.EncounterTypeNatureNode})
		}
		if _, err := d.Paint(data.PlaneArcanus, image.Pt(30, 20), maplib.MapBrush{Layer: maplib.PaintSite, Site: maplib.EncounterTypePlaneTower}); err != nil {
			t.Fatal(err)
		}
		lib := maplib.MapLibrary(t.TempDir())
		if err := lib.Save("Equinox", d.Snapshot(), false); err != nil {
			t.Fatal(err)
		}
		layout, err := lib.Load("Equinox")
		if err != nil {
			t.Fatal(err)
		}
		human := wizard
		if count == 1 {
			human.Retorts = []data.Retort{data.RetortMyrran}
			human.Race = data.RaceDwarf
			human.SetMagicLevel(data.LifeMagic, 8)
		}
		campaign, err := initializeCampaign(magic, options, human, layout)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(layout, d.Snapshot()) {
			t.Fatal("modified original map while settling")
		}
		if err := lib.Save("Equinox", maplib.BlankDraft(td, true).Snapshot(), true); err != nil {
			t.Fatal(err)
		}
		for _, g := range []*game.Game{campaign, reloadTestGame(t, campaign)} {
			if g.Sample || g.Model.Plane != homePlane(human) || len(g.Model.Players) != 6 || g.Model.Settings.LandSize != d.LandSize {
				t.Fatal("campaign used wrong starting conditions")
			}
			var placed [2]int
			var occupied [2]map[image.Point]bool
			for i, original := range d.Maps {
				occupied[i] = map[image.Point]bool{}
				m := g.GetMap(data.Plane(i))
				if !reflect.DeepEqual(m.Map.Terrain, original.Map.Terrain) || m.GetBonusTile(16, 11) != data.BonusCoal || m.GetEncounter(30, 20) == nil || m.GetMagicNode(13, 14) == nil || m.GetEncounter(13, 14) == nil {
					t.Fatal("painted features changed on", m.Plane)
				}
			}
			for _, p := range g.Model.Players {
				for _, c := range p.Cities {
					q := image.Pt(c.X, c.Y)
					if occupied[c.Plane][q] || q == image.Pt(16, 11) || g.GetMap(c.Plane).GetEncounter(c.X, c.Y) != nil {
						t.Fatal("invalid settlement", c.Plane, q)
					}
					occupied[c.Plane][q] = true
				}
				if p.GetBanner() == data.BannerBrown {
					continue
				}
				f := p.FindFortressCity()
				if f == nil || f.Plane != homePlane(p.Wizard) {
					t.Fatal("missing or misplaced capital")
				}
				q := image.Pt(f.X, f.Y)
				if (placed[f.Plane] < count) != slices.Contains(d.Starts[f.Plane], q) {
					t.Fatal("ignored or reused a marker", f.Plane, q)
				}
				placed[f.Plane]++
			}
			if placed[0]+placed[1] != 5 || placed[0] == 0 || placed[1] == 0 {
				t.Fatal("expected five capitals across two planes", placed)
			}
		}
	}
}

func TestIntroEventSwitch(t *testing.T) {
	magic := mapTestGame(t)
	td, err := terrain.ReadCampaignTerrain(magic.Cache)
	if err != nil {
		t.Fatal(err)
	}
	layout := maplib.BlankDraft(td, false).Snapshot()
	w := setup.WizardCustom{Name: "Merlin", Base: data.WizardMerlin, Race: data.RaceHighMen, Banner: data.BannerBlue}
	w.AddMagicLevel(data.LifeMagic, 5)
	w.AddMagicLevel(data.NatureMagic, 5)
	for _, difficulty := range []data.DifficultySetting{data.DifficultyIntro, data.DifficultyAverage} {
		options := setup.NewGameSettings{Difficulty: difficulty, Magic: data.MagicSettingNormal, Opponents: 1}
		g, err := initializeCampaign(magic, options, w, layout)
		if err != nil {
			t.Fatal(err)
		}
		if g.Settings.RandomEvents != (difficulty != data.DifficultyIntro) || !magic.Settings.RandomEvents {
			t.Errorf("%v new campaign events %v, menu %v", difficulty, g.Settings.RandomEvents, magic.Settings.RandomEvents)
		}
		// A human can toggle the option. Intro resets it on load even
		// when it was enabled, while other difficulties keep the choice.
		g.Settings.RandomEvents = difficulty == data.DifficultyIntro
		g.Settings.EnemySpells = false
		loaded := reloadTestGame(t, g)
		if loaded.Settings.RandomEvents || loaded.Settings.EnemySpells {
			t.Errorf("%v reload events %v, enemy spells %v", difficulty, loaded.Settings.RandomEvents, loaded.Settings.EnemySpells)
		}
	}
}
