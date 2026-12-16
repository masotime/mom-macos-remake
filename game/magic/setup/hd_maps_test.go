package setup

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestCampaignMapPicker(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	dir := t.TempDir()
	s := &NewGameScreen{Settings: defaultGameSettings()}
	s.UI = s.hdOptions()
	s.UseMapLibrary(dir)
	s.maps.terrain = &terrain.TerrainData{}
	keys := func(k ...ebiten.Key) { s.UI.HandleKeys(k) }
	// An empty library must still permit a randomly generated game.
	for range mapIndex + 1 {
		keys(ebiten.KeyTab)
	}
	keys(ebiten.KeySpace)
	if s.UI.GetHighestLayerValue() != 1 {
		t.Fatal("missing map dropdown")
	}
	keys(ebiten.KeyEscape)
	if s.State != NewGameStateRunning || s.SelectedMap() != nil {
		t.Fatal("cancelled the entire setup")
	}

	lib := maplib.MapLibrary(filepath.Join(dir, "Maps"))
	w := maplib.BlankDraft(nil, false).Snapshot()
	w.LandSize = 0
	for i := range 14 {
		w.Myrror.Starts = []image.Point{image.Pt(i+4, 7)}
		if err := lib.Save(fmt.Sprintf("Map %02d", i), w, false); err != nil {
			t.Fatal(err)
		}
	}
	keys(ebiten.KeyEnd)
	if len(s.UI.GetHighestLayer()) != 2 || s.SelectedMap() != nil {
		t.Fatal("missing scrollbar or navigated without committing")
	}
	keys(ebiten.KeyEnter)
	previous := s.SelectedMap()
	if previous == nil || previous.Myrror.Starts[0] != image.Pt(17, 7) || s.Settings.LandSize != 1 || s.UI.GetHighestLayerValue() != 0 {
		t.Fatal("selection changed random preferences, skipped the last entry or left a stale layer")
	}
	// List and select again while the studio replaces a file.
	keys(ebiten.KeySpace)
	if err := os.WriteFile(filepath.Join(dir, "Maps", "Map 13.mom-map"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	keys(ebiten.KeyEnter)
	if s.SelectedMap() != previous || s.UI.GetHighestLayerValue() != 1 {
		t.Fatal("failed read discarded the previous selection or lacked a notice")
	}
	notice := s.UI.GetHighestLayer()[0]
	notice.Escape(notice)
	keys(ebiten.KeyPageUp, ebiten.KeyEnter)
	if s.maps.name != "Map 04" {
		t.Fatal(s.maps.name)
	}
	// Land size is skipped while a saved layout controls the geography.
	keys(ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyHome, ebiten.KeyEnter)
	if s.Settings.LandSize != 1 || s.Settings.Magic != 0 {
		t.Fatal("changed the wrong setting", s.Settings)
	}
	keys(ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyHome, ebiten.KeyEnter)
	if s.SelectedMap() != nil || s.maps.name != "" {
		t.Fatal("could not switch back to random")
	}
	keys(ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyTab, ebiten.KeyEnd, ebiten.KeyEnter)
	if s.Settings.LandSize != 2 {
		t.Fatal("land size still locked")
	}
}

func TestCampaignMapRows(t *testing.T) {
	m := &optionMenu{mapNames: make([]string, 17), mapScroll: presetScroll{visible: 9, total: 17}}
	list := m.mapList()
	if list.Min.Y < 15 || list.Overlaps(optionField(mapIndex)) {
		t.Fatal("bad list placement", list)
	}
	m.navigateMaps(ebiten.KeyEnd)
	if m.mapRow(list.Min) != 8 || m.mapRow(list.Max.Sub(image.Pt(1, 1))) != 16 || m.mapRow(list.Max) != -1 {
		t.Fatal("wrong scrolled hit testing")
	}
	m.navigateMaps(ebiten.KeyHome)
	if m.mapRow(list.Min) != 0 {
		t.Fatal("unable to return to random map")
	}
}
