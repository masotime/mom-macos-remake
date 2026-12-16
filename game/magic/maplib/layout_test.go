package maplib

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestMapStudioGeneratedLayouts(t *testing.T) {
	td := campaignTerrain()
	lib := MapLibrary(filepath.Join(t.TempDir(), "Maps"))
	for size := range 3 {
		d := GenerateDraft(td, size)
		w := d.Snapshot()
		if err := lib.Save("Round trip", w, size > 0); err != nil {
			t.Fatal(err)
		}
		got, err := lib.Load("Round trip")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(w, got) || !reflect.DeepEqual(w, got.RestoreDraft(td).Snapshot()) {
			t.Fatal("file or editor changed the layout")
		}
		a, b := got.BuildWorlds(td, data.MagicSettingPowerful, data.DifficultyHard, nil)
		weak := 0
		for _, m := range []*Map{a, b} {
			original := d.Maps[m.Plane]
			if !reflect.DeepEqual(m.Map.Terrain, original.Map.Terrain) {
				t.Fatal("terrain changed", m.Plane)
			}
			l := got.Plane(m.Plane)
			for _, deposit := range l.Deposits {
				if m.GetBonusTile(deposit.At.X, deposit.At.Y) != deposit.Bonus {
					t.Fatal("missing deposit")
				}
			}
			for _, site := range l.Sites {
				p := site.At
				e := m.GetEncounter(p.X, p.Y)
				if e == nil || e.Type != site.Kind || e.Treasure == nil || e.ExploredBy == nil || e.weak != site.Weak {
					t.Fatal("missing or incomplete encounter", site)
				}
				if e.weak {
					weak++
				}
				if e.Type == EncounterTypePlaneTower && !reflect.DeepEqual(e.Treasure, a.GetEncounter(p.X, p.Y).Treasure) {
					t.Fatal("unpaired treasure")
				}
				if len(site.Zone) != 0 {
					n := m.GetMagicNode(p.X, p.Y)
					if n == nil || n.MeldingWizard != nil || len(site.Zone) != len(n.Zone) {
						t.Fatal("lost node", site)
					}
					for _, offset := range site.Zone {
						if !slices.Contains(n.Zone, offset) {
							t.Fatal("changed aura")
						}
					}
				}
			}
		}
		if weak != 32 {
			t.Fatal("lost weak sites", weak)
		}
		if !reflect.DeepEqual(w, got) {
			t.Fatal("guard roll mutated the saved layout")
		}
	}
}

func TestMapStudioBrushes(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		d := BlankDraft(campaignTerrain(), true)
		m := d.Maps[plane]
		paint := func(p image.Point, b MapBrush) {
			t.Helper()
			if changed, err := d.Paint(plane, p, b); !changed || err != nil {
				t.Fatal("painting", plane, p, b, err)
			}
			if err := d.Snapshot().Validate(); err != nil {
				t.Fatal(err)
			}
		}
		grass := MapBrush{Ground: terrain.Grass}
		erase := MapBrush{Layer: EraseFeature}
		p := image.Pt(9, 10)
		if _, err := d.Paint(plane, p, MapBrush{Layer: PaintStart}); err == nil {
			t.Fatal("start accepted at sea")
		}
		for _, g := range []terrain.TerrainType{terrain.Forest, terrain.Hill, terrain.Swamp, terrain.Tundra, terrain.Desert, terrain.Volcano, terrain.River, terrain.Mountain} {
			paint(p, MapBrush{Ground: g})
			if m.baseType(p) != g {
				t.Fatal("wrong terrain", g)
			}
		}
		for b := data.BonusWildGame; b <= data.BonusCrysxCrystal; b++ {
			paint(p, MapBrush{Layer: PaintResource, Bonus: b})
		}
		paint(p, grass)
		if m.GetBonusTile(9, 10) != data.BonusCrysxCrystal || m.Map.Terrain[9][10] != terrain.TileGrasslands1.Index(plane) {
			t.Fatal("lost overlay or painted legacy grass")
		}
		paint(p, erase)
		paint(p, MapBrush{Layer: PaintStart})
		before := d.Snapshot()
		for k := EncounterTypeLair; k <= EncounterTypeSorceryNode; k++ {
			paint(p, MapBrush{Layer: PaintSite, Site: k})
			if len(d.Starts[plane]) != 0 || m.GetEncounter(9, 10).Type != k {
				t.Fatal("site did not replace previous feature")
			}
			if twin := d.Maps[plane.Opposite()].GetEncounter(9, 10); (twin != nil) != (k == EncounterTypePlaneTower) {
				t.Fatal("unpaired tower", twin)
			}
		}
		if !slices.Equal(before.Plane(plane).Starts, []image.Point{p}) {
			t.Fatal("aliased start markers")
		}
		paint(p, erase)
		if m.baseType(p) != terrain.Grass || len(m.ExtraMap[p]) > 0 {
			t.Fatal("erased node left a ghost")
		}
		paint(p, MapBrush{Ground: terrain.Ocean})
		seam := image.Pt(0, 7)
		paint(seam, grass)
		if m.baseType(image.Pt(59, 7)) != terrain.Shore {
			t.Fatal("missing shore across seam")
		}
		paint(seam, MapBrush{Ground: terrain.Ocean})
		if m.baseType(image.Pt(59, 7)) != terrain.Ocean {
			t.Fatal("obsolete shore across seam")
		}
	}
}

func TestMapStudioLibrary(t *testing.T) {
	lib := MapLibrary(t.TempDir())
	w := BlankDraft(campaignTerrain(), true).Snapshot()
	for _, bad := range []string{"", "..", "/foo", "foo/bar", ".hidden", "../secret", "wizard:fred", "abc\n"} {
		if err := lib.Save(bad, w, false); err == nil {
			t.Fatal("bad filename", bad)
		}
	}
	if err := lib.Save("Straits", w, false); err != nil {
		t.Fatal(err)
	}
	if err := lib.Save("Straits", w, false); !errors.Is(err, os.ErrExist) {
		t.Fatal("expected overwrite protection", err)
	}
	if names, err := lib.Names(); err != nil || !slices.Equal(names, []string{"Straits"}) {
		t.Fatal("names", names, err)
	}
	w.Arcanus.Tiles[2] = -1
	if err := lib.Save("Straits", w, true); err == nil {
		t.Fatal("invalid terrain accepted")
	}
	if _, err := lib.Load("Straits"); err != nil {
		t.Fatal("lost prior file", err)
	}
	w.Arcanus.Tiles[2] = terrain.IndexNatNode
	if err := w.Validate(); err == nil {
		t.Fatal("orphaned node")
	}
	w.Arcanus.Tiles[2] = terrain.IndexGrass1
	w.Arcanus.Sites = []LayoutSite{{At: image.Pt(2, 0), Kind: EncounterTypePlaneTower}}
	if err := w.Validate(); err == nil {
		t.Fatal("orphaned tower")
	}
	path, _ := lib.path("Straits")
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.Load("Straits"); err == nil {
		t.Fatal("truncated file accepted")
	}
}

func TestMapStudioRejectsConflictsBeforeChangingMap(t *testing.T) {
	d := BlankDraft(campaignTerrain(), false)
	plane := data.PlaneMyrror
	p := image.Pt(14, 21)
	if _, err := d.Paint(plane, p, MapBrush{Layer: PaintSite, Site: EncounterTypeSorceryNode}); err != nil {
		t.Fatal(err)
	}
	w := d.Snapshot()
	// A different entrance on the other side, or a second node on this
	// aura, would make the layout ambiguous.
	if _, err := d.Paint(plane.Opposite(), p, MapBrush{Layer: PaintSite, Site: EncounterTypePlaneTower}); err == nil {
		t.Fatal("overwrote a feature on the other plane")
	}
	if _, err := d.Paint(plane, p.Add(image.Pt(0, 1)), MapBrush{Layer: PaintSite, Site: EncounterTypeNatureNode}); err == nil {
		t.Fatal("overlapping auras")
	}
	if !reflect.DeepEqual(w, d.Snapshot()) {
		t.Fatal("failed paint changed the layout")
	}
	w.Myrror.Sites[0].Zone[1] = image.Pt(42, 42)
	if err := w.Validate(); err == nil {
		t.Fatal("accepted corrupt node footprint")
	}
}
