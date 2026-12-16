package game

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

func useHDMap(t *testing.T) {
	t.Helper()
	hd, wide, size, geom := scale.HD, scale.Wide, scale.ScaleAmount, scale.ScaledGeom
	t.Cleanup(func() { scale.HD, scale.Wide, scale.ScaleAmount, scale.ScaledGeom = hd, wide, size, geom })
	scale.HD, scale.Wide = true, true
	scale.UpdateScale(7)
}

func TestHDSelectionShader(t *testing.T) {
	_ = selectionShader()
}

func TestHDMapPicking(t *testing.T) {
	useHDMap(t)
	world := &maplib.Map{Map: terrain.MakeMap(100, 100)}
	g := Game{Model: &GameModel{ArcanusMap: world, Plane: data.PlaneArcanus}}
	view := g.hd.mapRect()
	if view != image.Rect(0, 90, 2100, 1440) || !g.InOverworldArea(0, 90) || !g.InOverworldArea(2099, 1439) ||
		g.InOverworldArea(2100, 90) || g.InOverworldArea(0, 89) || g.InOverworldArea(0, 1440) {
		t.Fatalf("map hit region does not match the 1440p viewport %v", view)
	}

	for level := 4; level <= 12; level++ {
		g.hd.setZoom(level)
		for _, cx := range []int{0, 50, 99} {
			for _, cy := range []int{0, 1, 50, 98, 99} {
				g.Camera = camera.MakeCameraAt(cx, cy)
				checkHDProjection(t, &g, level)
			}
		}
	}
}

func checkHDProjection(t *testing.T, g *Game, level int) {
	t.Helper()
	world := g.Model.CurrentMap()
	view := g.hd.mapRect()
	original := g.Camera
	cam := g.hd.project(g.Camera, world.Height())
	center := image.Pt(original.X, original.Y)

	// At full zoom, a tile takes 150×135 pixels. Clamp the top edge to land
	// while keeping the camera centered horizontally across the world seam.
	w, h := 150*float64(level)/12, 135*float64(level)/12
	cols, rows := float64(view.Dx())/w, float64(view.Dy())/h
	left := float64(center.X) - cols/2
	top := max(0.0, min(float64(center.Y)-rows/2, float64(world.Height())-rows))
	for y := int(math.Floor(top)); y < int(math.Ceil(top+rows)); y++ {
		for x := int(math.Floor(left)); x < int(math.Ceil(left+cols)); x++ {
			px, py := (float64(x)-left)*w, (float64(y)-top)*h+float64(view.Min.Y)
			r := g.hd.tileRect(cam, x, y)
			// Half-pixel rounding can go either way at a shared edge.
			const tolerance = 0.500001
			if math.Abs(float64(r.Min.X)-px) > tolerance || math.Abs(float64(r.Max.X)-px-w) > tolerance ||
				math.Abs(float64(r.Min.Y)-py) > tolerance || math.Abs(float64(r.Max.Y)-py-h) > tolerance {
				t.Fatalf("zoom %d center %v tile (%d,%d) drew %v, expected (%.2f,%.2f) size %.2f×%.2f", level, center, x, y, r, px, py, w, h)
			}
			visible := r.Intersect(view)
			if visible.Empty() {
				continue
			}
			q := visible.Min.Add(visible.Size().Div(2))
			// Hover outlines use the unwrapped column. Game actions use wrapped X.
			hover := g.hd.pick(cam, float64(q.X), float64(q.Y))
			tx, ty := g.ScreenToTile(float64(q.X), float64(q.Y))
			if hover != image.Pt(x, y) || tx != world.WrapX(x) || ty != y || ty < 0 || ty >= world.Height() {
				t.Fatalf("zoom %d center %v tile (%d,%d) click %v gave hover %v and target (%d,%d)", level, center, x, y, q, hover, tx, ty)
			}
		}
	}
	if g.Camera != original {
		t.Fatal("projecting the map mutated the campaign camera")
	}
}

func TestHDZoomControls(t *testing.T) {
	var v hdView
	if v.zoomLevel() != 6 || v.sizeLabel() != "28 × 20" {
		t.Fatalf("unexpected default view %s", v.sizeLabel())
	}
	for _, want := range []int{8, 12, 6, 8} {
		v.cycleZoom()
		if got := v.zoomLevel(); got != want {
			t.Fatalf("V selected level %d, wanted %d", got, want)
		}
	}
	v.setZoom(4)
	v.cycleZoom()
	if v.zoomLevel() != 6 {
		t.Fatal("V did not return from the widest view to the default")
	}

	// Step past both ends of the range, as repeated +/− clicks can do.
	v.setZoom(4)
	for _, step := range []int{1, -1} {
		for range 9 {
			want := max(4, min(12, v.zoomLevel()+step))
			v.adjustZoom(step, func() error { return nil })
			if v.zoomLevel() != want || v.fraction != 0 {
				t.Fatalf("step %+d ended at %d + %v, wanted %d", step, v.zoomLevel(), v.fraction, want)
			}
		}
	}
}

func TestHDLoadRetainsZoom(t *testing.T) {
	current := Game{Camera: camera.MakeCameraAt(17, 42)}
	current.hd.setZoom(9)
	current.hd.fraction = -.25
	current.hd.fog.pixels = []byte{5}
	center := camera.MakeCameraAt(62, 38)
	loaded := Game{Camera: center}
	loaded.InheritMapView(&current)
	if loaded.hd.zoomLevel() != 9 || loaded.hd.fraction != 0 || loaded.Camera != center || loaded.hd.fog.pixels != nil {
		t.Fatal("load must preserve the chosen zoom and use the new campaign’s camera and fog")
	}
}

func TestHDMiniMapAndControls(t *testing.T) {
	var v hdView
	mini := v.miniRect()
	for _, size := range []image.Point{{60, 40}, {100, 100}, {200, 150}} {
		m := &maplib.Map{Map: terrain.MakeMap(size.Y, size.X)}
		inset := v.insetLayout(m)
		r := inset.rect
		if !r.In(mini) || r.Dx() < size.X || r.Dy() < size.Y {
			t.Fatalf("plane %v does not fit in the minimap %v", size, r)
		}
		// Each tile must stay reachable, even on a much larger legacy plane.
		for y := range size.Y {
			for x := range size.X {
				q := r.Min.Add(image.Pt((2*x+1)*r.Dx()/(2*size.X), (2*y+1)*r.Dy()/(2*size.Y)))
				if got := inset.target(camera.MakeCameraAt(7, 9), q, q, false); got != image.Pt(x, y) {
					t.Fatalf("plane %v click %v returned %v, want (%d,%d)", size, q, got, x, y)
				}
			}
		}
	}
	controls := []image.Rectangle{mini, v.minus(), v.zoom(), v.plus(), v.centerUnit(), v.capital(), v.mapRect()}
	for i := range tabLabels {
		controls = append(controls, v.tab(i))
	}
	for i := range 9 {
		controls = append(controls, v.slot(i))
	}
	for i := range 4 {
		controls = append(controls, v.action(i))
	}
	for i, r := range controls {
		if r.Empty() || !r.In(image.Rect(0, 0, scale.HDWidth, scale.HDHeight)) {
			t.Fatalf("control %v outside 1440p", r)
		}
		for _, other := range controls[:i] {
			if r.Overlaps(other) {
				t.Fatalf("overlap %v with %v", r, other)
			}
		}
	}
}

func TestHDMapDrawerPersistence(t *testing.T) {
	useHDMap(t)
	g := Game{HudUI: &uilib.UI{}}
	g.hd.setZoom(7)
	draw := func(*ebiten.Image) {}
	check := func(stage string, wide bool) {
		t.Helper()
		if g.FullWidth() != wide || g.hd.zoomLevel() != 7 {
			t.Fatalf("%s: wide=%t, zoom=%d, wanted wide=%t, zoom=7", stage, g.FullWidth(), g.hd.zoomLevel(), wide)
		}
	}
	g.PushDrawer(draw)
	g.HudUI.AddGroup(uilib.MakeGroup())
	group := uilib.MakeGroup()
	g.HudUI.AddGroup(group)
	check("empty groups", true)
	group.AddElement(&uilib.UIElement{Layer: 1})
	check("modal", false)
	g.HudUI.RemoveGroup(group)
	check("dismissed modal", true)

	g.pushMapDrawer(draw)
	check("map effect", true)
	g.PushDrawer(draw)
	check("centered screen", false)
	g.PopDrawer()
	check("resumed map effect", true)

	// A nested map task owns its own UI. Only the top drawer's modal
	// state should decide how the next click is interpreted.
	task := &uilib.UI{}
	g.pushMapLayer(task, draw)
	g.HudUI.AddGroup(group)
	check("map task over a suspended modal", true)
	task.AddGroup(group)
	check("task modal", false)
	task.RemoveGroup(group)
	check("dismissed task modal", true)
	g.PopDrawer()
	check("restored map effect with its modal", false)
	g.HudUI.RemoveGroup(group)
	check("resumed map effect after task", true)
	g.PopDrawer()
	check("resumed map", true)
	g.PushDrawer(draw)
	check("reused drawer depth", false)
	g.PopDrawer()
	check("closed centered screen", true)
}

func TestTurnNotice(t *testing.T) {
	for _, row := range []struct {
		tick  uint64
		msg   string
		alpha float32
	}{
		{0, "", 0}, {6, "", 0}, {13, "Resolving turn…", .5}, {20, "Resolving turn…", 1},
		{59, "Resolving turn…", 1}, {60, "Resolving turn  ·  1 s", 1}, {128, "Resolving turn  ·  2 s", 1},
	} {
		if msg, alpha := turnNotice(row.tick); msg != row.msg || alpha != row.alpha {
			t.Errorf("tick %d produced %q at %g", row.tick, msg, alpha)
		}
	}
}

// An integer pointer on the first pixel of a painted square must never
// select the neighbour. Test both axes separately since the camera has
// no rotation and the rectangle is the product of the two intervals.
func TestHDPointerMatchesTileEdges(t *testing.T) {
	useHDMap(t)
	world := &maplib.Map{Map: terrain.MakeMap(100, 100)}
	g := Game{Model: &GameModel{ArcanusMap: world, Plane: data.PlaneArcanus}}
	view := g.hd.mapRect()
	center := view.Min.Add(view.Size().Div(2))
	count, mismatch := 0, 0
	for level := hdMinZoom; level <= camera.ZoomMax; level++ {
		g.hd.setZoom(level)
		for _, c := range []int{0, 1, 50, 98, 99} {
			g.Camera = camera.MakeCameraAt(c, c)
			for _, moving := range []bool{false, true} {
				g.hd.fraction = 0
				g.Camera.SetOffset(0, 0)
				if moving {
					g.hd.fraction = 1 - math.Sin(3*math.Pi/14)
					if level == camera.ZoomMax {
						g.hd.fraction = -g.hd.fraction
					}
					g.Camera.SetOffset(-.333, .875)
				}
				cam := g.hd.project(g.Camera, world.Height())
				check := func(pt image.Point) {
					count++
					x, y := float64(pt.X), float64(pt.Y)
					u := g.hd.pick(cam, x, y)
					r := g.hd.tileRect(cam, u.X, u.Y)
					tx, ty := g.ScreenToTile(x, y)
					if !pt.In(r) || world.WrapX(u.X) != tx || u.Y != ty || ty < 0 || ty >= world.Height() {
						mismatch++
						if mismatch <= 3 {
							t.Logf("zoom %g centered at %d pointer %v picked %v within %v, target (%d,%d)",
								float64(level)+g.hd.fraction, c, pt, u, r, tx, ty)
						}
					}
				}
				for x := view.Min.X; x < view.Max.X; x++ {
					check(image.Pt(x, center.Y))
				}
				for y := view.Min.Y; y < view.Max.Y; y++ {
					check(image.Pt(center.X, y))
				}
			}
		}
	}
	t.Logf("%d pointer checks, %d outside their target", count, mismatch)
	if mismatch != 0 {
		t.Fail()
	}
}
