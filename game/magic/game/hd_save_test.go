package game

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func viewFixture() (*Game, *playerlib.Player) {
	p := &playerlib.Player{Stacks: []*playerlib.UnitStack{playerlib.MakeUnitStack(), playerlib.MakeUnitStack()}}
	g := &Game{Model: &GameModel{Plane: data.PlaneMyrror, Players: []*playerlib.Player{p},
		MyrrorMap: &maplib.Map{Map: &terrain.Map{Terrain: [][]int{{1, 1}, {1, 1}, {1, 1}}}}}}
	return g, p
}

func TestSavedViewAcrossLoad(t *testing.T) {
	for _, selected := range []int{0, 1, 2} {
		g, p := viewFixture()
		g.Camera.Center(2, 1)
		g.hd.setZoom(8)
		if selected > 0 {
			p.SelectedStack = p.Stacks[selected-1]
		}
		b, err := json.Marshal(g.saveMapView())
		if err != nil {
			t.Fatal(err)
		}
		var view SavedMapView
		if err = json.Unmarshal(b, &view); err != nil {
			t.Fatal(err)
		}
		if view != (SavedMapView{X: 2, Y: 1, Zoom: 8, Stack: selected}) {
			t.Fatalf("view %d saved as %s", selected, b)
		}
		loaded, human := viewFixture()
		human.SelectedStack = human.Stacks[0]
		loaded.restoreMapView(&view)
		// A load made through Game also inherits from the previous session.
		g.hd.setZoom(4)
		loaded.InheritMapView(g)
		if !loaded.HasSavedMapView() || *loaded.saveMapView() != view {
			t.Fatalf("restored %s as %+v", b, loaded.saveMapView())
		}
		if selected == 0 && human.SelectedStack != nil {
			t.Fatal("idle turn picked an army")
		}
		if selected != 0 && human.SelectedStack != human.Stacks[selected-1] {
			t.Fatal("lost army selection")
		}
	}
}

func TestLoadFallenHeroesInActiveStacks(t *testing.T) {
	useHDMap(t)
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	alone, fallen, wounded := p.HeroPool[hero.HeroBrax], p.HeroPool[hero.HeroFang], p.HeroPool[hero.HeroBShan]
	if !p.AddHero(alone, 1, 1, data.PlaneArcanus) || !p.AddHero(fallen, 2, 2, data.PlaneMyrror) || !p.AddHero(wounded, 2, 2, data.PlaneMyrror) {
		t.Fatal("could not deploy the heroes")
	}
	alone.AdjustHealth(-alone.GetHealth())
	fallen.AdjustHealth(-fallen.GetHealth())
	fallen.SetStatus(hero.StatusUnavailable)
	wounded.AdjustHealth(1 - wounded.GetHealth())
	m.Plane = data.PlaneMyrror
	p.SelectedStack = p.FindStackByUnit(wounded)
	p.SelectedStack.SetActive(wounded, false)
	p.CastingSpell = spellbook.Spell{Name: "Flight"}
	p.CastingSpellTarget = wounded
	m.allSpells.AddSpell(p.CastingSpell)

	g := &Game{Model: m}
	g.hd.setZoom(6)
	for range 2 {
		saved := SerializeModel(g.Model, "Recall", nil)
		saved.Overworld = g.saveMapView()
		g = &Game{Model: MakeModelFromSerialized(&saved, nil, nil, m.allSpells, m.ArtifactPool, m.BuildingInfo, m.ArcanusMap.Data)}
		g.restoreCampaignState(&saved)
		p = g.Model.GetHumanPlayer()
		wounded = p.Heroes[2]
		if len(p.Stacks) != 1 || p.SelectedStack != p.Stacks[0] || p.SelectedStack.Size() != 1 ||
			wounded == nil || !p.SelectedStack.ContainsUnit(wounded) || p.SelectedStack.IsActive(wounded) ||
			wounded.GetHealth() != 1 || p.CastingSpellTarget != wounded {
			t.Fatal("lost surviving hero, selection or spell target")
		}
		if p.Heroes[0] != nil || p.Heroes[1] != nil || len(p.GetDeadHeroes()) != 1 ||
			p.GetDeadHeroes()[0] != p.HeroPool[hero.HeroBrax] || p.HeroPool[hero.HeroFang].Status != hero.StatusUnavailable {
			t.Fatal("fallen hero still employed or resurrection eligibility changed")
		}
	}
}

func TestMapViewFallback(t *testing.T) {
	old, _ := viewFixture()
	old.hd.setZoom(10)
	for _, view := range []*SavedMapView{nil, {}, {Zoom: camera.ZoomMax + 1}, {Zoom: 6, Stack: -1}, {Zoom: 6, Stack: 3}, {Zoom: 6, Y: -1}, {Zoom: 6, Y: 2}} {
		g, p := viewFixture()
		g.Camera.Center(1, 1)
		p.SelectedStack = p.Stacks[1]
		g.restoreMapView(view)
		g.InheritMapView(old)
		if g.HasSavedMapView() || g.Camera.X != 1 || g.Camera.Y != 1 || g.hd.zoomLevel() != 10 || p.SelectedStack != p.Stacks[1] {
			t.Fatalf("invalid or legacy view %+v replaced the defaults", view)
		}
	}
	for _, x := range []int{-1, 4, math.MinInt, math.MaxInt} {
		g, _ := viewFixture()
		g.restoreMapView(&SavedMapView{X: x, Zoom: 6})
		if !g.HasSavedMapView() || g.Camera.X != (x%3+3)%3 {
			t.Errorf("world seam %d -> %d", x, g.Camera.X)
		}
	}
	for _, g := range []*Game{{}, {Model: &GameModel{}}, {Model: &GameModel{Players: []*playerlib.Player{{}}, ArcanusMap: &maplib.Map{Map: &terrain.Map{}}}}} {
		g.restoreMapView(&SavedMapView{Zoom: 6})
		if g.HasSavedMapView() {
			t.Fatal("view restored without a world")
		}
	}
}
