package studio

import (
	"image"
	"math"
	"reflect"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestMapStudioProjection(t *testing.T) {
	v := mapView{}
	first, last := mapCanvas.Min, mapCanvas.Max.Sub(image.Pt(1, 1))
	if v.tile(first) != image.Pt(0, 0) || v.tile(last) != image.Pt(59, 39) {
		t.Fatal("overview clipped")
	}
	p := image.Pt(410, 739)
	x, y := v.point(p)
	for i := range zoomSteps {
		if i > 0 {
			v.zoomAt(p, 1)
		}
		u, w := v.point(p)
		if math.Abs(x-u) > .0001 || math.Abs(y-w) > .0001 {
			t.Fatal("zoom anchor moved")
		}
		for y := first.Y; y <= last.Y; y += 17 {
			for x := first.X; x <= last.X; x += 17 {
				q := image.Pt(x, y)
				tile := v.tile(q)
				if !tile.In(image.Rect(0, 0, 60, 40)) {
					t.Fatal(tile)
				}
				r := image.Rectangle{Min: v.pixel(tile), Max: v.pixel(tile.Add(image.Pt(1, 1)))}
				if !q.In(r.Inset(-1)) {
					t.Fatal("brush disagrees with viewport", tile, r, q)
				}
			}
		}
	}
	v.move(500, 500)
	if v.tile(last) != image.Pt(59, 39) {
		t.Fatal("right and bottom unreachable")
	}
	v.move(-500, -500)
	if v.tile(first) != image.Pt(0, 0) {
		t.Fatal("left and top unreachable")
	}
}

func TestMapStudioControls(t *testing.T) {
	a, err := NewMapStudio(classic(t), maplib.MapLibrary(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	click := func(p image.Point) {
		a.updateMap(mapInput{cursor: p, left: true, held: true})
		a.updateMap(mapInput{cursor: p})
	}
	choose := func(name string) {
		t.Helper()
		options := a.mapButtons()
		if a.dialog != nil {
			options = a.dialogButtons()
		}
		for _, c := range options {
			if c.label == name && !c.disabled {
				click(c.r.Min.Add(c.r.Size().Div(2)))
				return
			}
		}
		t.Fatal("unreachable button", name)
	}
	cell := func(x, y int) image.Point { return a.view.pixel(image.Pt(x, y)).Add(image.Pt(10, 10)) }
	choose("New map")
	choose("Grassland")
	choose("Create map")
	choose("Mountain")
	a.updateMap(mapInput{cursor: cell(9, 12), left: true, held: true})
	a.updateMap(mapInput{cursor: cell(13, 12), held: true})
	a.updateMap(mapInput{cursor: cell(17, 12)})
	if a.index != 1 {
		t.Fatal("drag should be one edit")
	}
	for x := 9; x <= 17; x++ {
		if a.draft.Maps[0].GetTile(x, 12).Tile.TerrainType() != terrain.Mountain {
			t.Fatal("skipped tile", x)
		}
	}
	choose("Resources")
	choose("Coal")
	click(cell(11, 12))
	choose("Undo")
	if a.draft.Maps[0].GetBonusTile(11, 12) != data.BonusNone {
		t.Fatal("undo")
	}
	choose("Redo")
	choose("Myrror")
	choose("Nodes & sites")
	choose("Tower")
	click(cell(29, 20))
	choose("Arcanus")
	if a.draft.Maps[0].GetEncounter(29, 20) == nil {
		t.Fatal("missing tower")
	}
	choose("Undo")
	for _, m := range a.draft.Maps {
		if m.GetEncounter(29, 20) != nil {
			t.Fatal("partial tower undo")
		}
	}
	choose("Mark start")
	a.updateMap(mapInput{cursor: cell(12, 15), left: true, held: true})
	a.updateMap(mapInput{cursor: cell(16, 15)})
	if len(a.draft.Starts[0]) != 1 {
		t.Fatal("unintended multiple starts")
	}
	choose("Save")
	a.updateMap(mapInput{chars: []rune("Two shores")})
	choose("Save")
	if a.dirty() || a.name != "Two shores" {
		t.Fatal("save failed", a.dialog)
	}
	saved := a.draft.Snapshot()
	choose("Save as")
	choose("Save")
	if a.dialog == nil || a.dialog.action != mapReplace {
		t.Fatal("missing overwrite protection")
	}
	choose("Cancel")
	choose("Cancel")
	a.updateMap(mapInput{cursor: cell(11, 12), left: true, alt: true})
	if a.brush.Bonus != data.BonusCoal || a.tab != 2 {
		t.Fatal("sampling")
	}
	a.updateMap(mapInput{cursor: cell(11, 12), right: true, rightHeld: true})
	a.updateMap(mapInput{cursor: cell(11, 12)})
	if a.draft.Maps[0].GetBonusTile(11, 12) != data.BonusNone {
		t.Fatal("right-click erase")
	}
	a.updateMap(mapInput{close: true})
	if a.quit || a.dialog == nil || a.dialog.action != mapDiscard {
		t.Fatal("unsaved changes lost")
	}
	choose("Cancel")
	choose("Open")
	choose("Discard edits")
	choose("Two shores")
	choose("Open")
	if a.dirty() || !reflect.DeepEqual(saved, a.draft.Snapshot()) {
		t.Fatal("loaded layout does not match")
	}
}

func TestMapStudioGestures(t *testing.T) {
	a, err := NewMapStudio(classic(t), maplib.MapLibrary(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	p := image.Pt(960, 690)
	a.updateMap(mapInput{cursor: p, wheel: 1})
	if a.view.zoom != 1 {
		t.Fatal("wheel")
	}
	prev := a.view
	a.updateMap(mapInput{cursor: p, left: true, held: true, space: true})
	a.updateMap(mapInput{cursor: p.Add(image.Pt(150, 86))})
	if a.view.x >= prev.x || a.view.y >= prev.y || a.dirty() {
		t.Fatal("space drag")
	}
	a.updateMap(mapInput{keys: []ebiten.Key{ebiten.KeyTab, ebiten.KeyDigit0, ebiten.KeyG, ebiten.KeyA}})
	if a.plane != data.PlaneMyrror || a.view != (mapView{}) || !a.grid || !a.auras {
		t.Fatal("view shortcuts")
	}
	for tab := range palettes {
		a.tab = tab
		buttons := a.mapButtons()
		for i, c := range buttons {
			if c.r.Overlaps(mapCanvas) || !c.r.In(image.Rect(0, 0, 2560, 1440)) {
				t.Fatal(c.label, c.r)
			}
			for _, b := range buttons[:i] {
				if b.r.Overlaps(c.r) {
					t.Fatal("overlap", b.label, c.label)
				}
			}
		}
	}
}

func TestStudioStartingSiteSurvey(t *testing.T) {
	a, err := NewMapStudio(classic(t), maplib.MapLibrary(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a.reset(maplib.BlankDraft(a.td, true), "")
	a.brush = maplib.MapBrush{Layer: maplib.PaintStart}
	p := image.Pt(3, 12)
	a.updateMap(mapInput{cursor: a.view.pixel(p).Add(image.Pt(10, 10))})
	if c := a.previewCapital(); c == nil || c.blocked == nil {
		t.Fatal("water accepted")
	}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		a.plane = plane
		for _, q := range []image.Point{p, image.Pt(56, 12)} {
			if _, err := a.draft.Paint(plane, q, maplib.MapBrush{Ground: terrain.Grass}); err != nil {
				t.Fatal(err)
			}
			if _, err := a.draft.Paint(plane, q, a.brush); err != nil {
				t.Fatal(err)
			}
		}
		c := a.previewCapital()
		if c == nil || c.blocked != nil || !c.island || len(c.area) != 21 || c.nearest != 7 {
			t.Fatal("expected island with a nearby start across the seam", plane, c)
		}
		next := p.Add(image.Pt(1, 0))
		for _, brush := range []maplib.MapBrush{{Ground: terrain.Hill}, {Layer: maplib.PaintResource, Bonus: data.BonusGoldOre}} {
			if _, err := a.draft.Paint(plane, next, brush); err != nil {
				t.Fatal(err)
			}
		}
		after := a.previewCapital()
		if after.island || after.site.Production <= c.site.Production || after.site != a.draft.Maps[plane].Survey(p.X, p.Y, nil) {
			t.Fatal("survey failed to refresh after painting")
		}
		if a.draft.CheckStart(plane, next) == nil {
			t.Fatal("ignored a resource")
		}
	}
	a.brush = maplib.MapBrush{Layer: maplib.EraseFeature}
	if a.previewCapital() != nil {
		t.Fatal("survey stayed active outside Mark start")
	}
}

func TestStudioNodePreviewsAreTransient(t *testing.T) {
	a, err := NewMapStudio(classic(t), maplib.MapLibrary(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	m := a.draft.Maps[a.plane]
	p := m.GetMagicNodeLocations()[0]
	src := m.GetMagicNode(p.X, p.Y)
	checkWild := func() {
		t.Helper()
		n := a.previewNode(src)
		if n.MeldingWizard != nil || n.GuardianSpiritMeld || n.Warped {
			t.Fatal("preview left a claim on a wild node")
		}
	}
	choose := func(name string) {
		t.Helper()
		for _, b := range a.mapButtons() {
			if b.label == name {
				p := b.r.Min.Add(b.r.Size().Div(2))
				a.updateMap(mapInput{cursor: p, left: true, held: true})
				a.updateMap(mapInput{cursor: p})
				return
			}
		}
		t.Fatal("missing control", name)
	}
	choose("Nodes & sites")
	choose("blue")
	if !a.showMelds() || a.nodeView.mode != nodeMelded {
		t.Fatal("banner did not enable preview")
	}
	for i, label := range nodeModes {
		choose(label)
		if a.nodeView.mode != i || a.showMelds() != (i != nodeWild) {
			t.Fatal(label)
		}
		if i == nodeWild {
			checkWild()
		}
		for banner := data.BannerGreen; banner <= data.BannerYellow; banner++ {
			choose(banner.String())
			n := a.previewNode(src)
			if n.MeldingWizard == nil || n.MeldingWizard.GetBanner() != banner ||
				n.GuardianSpiritMeld != (i == nodeGuardian) || n.Warped != (i == nodeWarped) {
				t.Fatal("incorrect preview", label, banner)
			}
		}
	}
	choose("Myrror")
	if !a.showMelds() || a.nodeView.mode != nodeWarped {
		t.Fatal("could not compare planes")
	}
	choose("Resources")
	checkWild()
	if a.showMelds() || a.dirty() || !reflect.DeepEqual(a.draft.Snapshot(), a.saved) {
		t.Fatal("preview became an edit")
	}
}
