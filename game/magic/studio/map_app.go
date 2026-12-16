package studio

import (
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

var mapCanvas = box(32, 116, 1920, 1152)
var zoomSteps = [...]float64{1, 1.5, 2, 3, 4.5, 6, 9}

type mapView struct {
	zoom int
	x, y float64
}

func (v mapView) span() (float64, float64) {
	z := zoomSteps[v.zoom]
	return 60 / z, 40 / z
}

func (v mapView) point(p image.Point) (float64, float64) {
	w, h := v.span()
	return v.x + float64(p.X-mapCanvas.Min.X)*w/float64(mapCanvas.Dx()),
		v.y + float64(p.Y-mapCanvas.Min.Y)*h/float64(mapCanvas.Dy())
}

func (v mapView) tile(p image.Point) image.Point {
	x, y := v.point(p)
	return image.Pt(int(math.Floor(x)), int(math.Floor(y)))
}

func (v mapView) pixel(p image.Point) image.Point {
	w, h := v.span()
	return image.Pt(int(math.Round((float64(p.X)-v.x)*float64(mapCanvas.Dx())/w)),
		int(math.Round((float64(p.Y)-v.y)*float64(mapCanvas.Dy())/h))).Add(mapCanvas.Min)
}

func (v *mapView) move(dx, dy float64) {
	w, h := v.span()
	v.x = max(0, min(60-w, v.x+dx))
	v.y = max(0, min(40-h, v.y+dy))
}

func (v *mapView) zoomAt(p image.Point, step int) {
	x, y := v.point(p)
	v.zoom = max(0, min(len(zoomSteps)-1, v.zoom+step))
	u, t := v.point(p)
	v.move(x-u, y-t)
}

type mapInput struct {
	cursor                                                          image.Point
	left, right, held, rightHeld, space, alt, command, shift, close bool
	wheel                                                           float64
	keys                                                            []ebiten.Key
	chars                                                           []rune
}

func readMapInput() mapInput {
	_, dy := ebiten.Wheel()
	key := ebiten.IsKeyPressed
	return mapInput{
		cursor: image.Pt(ebiten.CursorPosition()), wheel: dy,
		left:      inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		right:     inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		held:      ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		rightHeld: ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight),
		space:     key(ebiten.KeySpace), alt: key(ebiten.KeyAlt), shift: key(ebiten.KeyShift),
		command: key(ebiten.KeyMeta) || key(ebiten.KeyControl),
		keys:    inpututil.AppendJustPressedKeys(nil), chars: ebiten.AppendInputChars(nil),
		close: ebiten.IsWindowBeingClosed(),
	}
}

type mapDrag struct {
	pan, erase, changed, inside bool
	last                        image.Point
	seen                        map[image.Point]bool
}

// MapStudio is independent of the animation playback loop. It has a single
// edit history across the two planes, including both ends of a tower.
type MapStudio struct {
	td              *terrain.TerrainData
	draft           *maplib.MapDraft
	library         maplib.MapLibrary
	name            string
	history         []*maplib.WorldLayout
	saved           *maplib.WorldLayout
	index           int
	plane           data.Plane
	view            mapView
	grid, auras     bool
	nodeView        nodePreview
	tab, radius     int
	brush           maplib.MapBrush
	drag            *mapDrag
	cursor, inspect image.Point
	tick            uint64
	wheel           float64
	nextZoom        uint64
	info            string
	until           uint64
	warn            bool
	dialog          *mapDialog
	quit            bool
	swatches        [2][]*ebiten.Image
}

func NewMapStudio(cache *lbx.LbxCache, lib maplib.MapLibrary) (*MapStudio, error) {
	if cache == nil {
		return nil, fmt.Errorf("Map Studio needs the local Classic terrain archives")
	}
	td, err := terrain.ReadCampaignTerrain(cache)
	if err != nil {
		return nil, err
	}
	a := &MapStudio{td: td, library: lib, brush: maplib.MapBrush{Ground: terrain.Forest}}
	a.reset(maplib.GenerateDraft(td, 1), "")
	return a, nil
}

func (a *MapStudio) reset(d *maplib.MapDraft, name string) {
	a.draft, a.name, a.dialog, a.drag = d, name, nil, nil
	a.plane, a.view, a.inspect = data.PlaneArcanus, mapView{}, image.Pt(30, 20)
	a.wheel, a.nextZoom = 0, 0
	a.history = []*maplib.WorldLayout{d.Snapshot()}
	a.saved, a.index, a.info = a.history[0], 0, ""
}

func (a *MapStudio) dirty() bool {
	return a.saved != a.history[a.index] || (a.drag != nil && a.drag.changed)
}

func (a *MapStudio) notice(s string, warn bool) {
	a.info, a.until, a.warn = s, a.tick+180, warn
}

func (a *MapStudio) endStroke() {
	if a.drag != nil && a.drag.changed {
		a.history = append(a.history[:a.index+1], a.draft.Snapshot())
		if len(a.history) > 65 {
			a.history = slices.Delete(a.history, 0, 1)
		}
		a.index = len(a.history) - 1
	}
	a.drag = nil
}

func (a *MapStudio) undo(delta int) {
	a.endStroke()
	if i := a.index + delta; i >= 0 && i < len(a.history) {
		a.draft, a.index, a.info = a.history[i].RestoreDraft(a.td), i, ""
	}
}

func (a *MapStudio) brushRadius() int {
	if a.brush.Layer == maplib.PaintTerrain && (a.drag == nil || !a.drag.erase) {
		return a.radius
	}
	return 0
}

func (a *MapStudio) stamp(center image.Point) {
	b := a.brush
	if a.drag.erase {
		b = maplib.MapBrush{Layer: maplib.EraseFeature}
	}
	r := a.brushRadius()
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			p := center.Add(image.Pt(dx, dy))
			if a.drag.seen[p] || !p.In(image.Rect(0, 0, 60, 40)) {
				continue
			}
			a.drag.seen[p] = true
			changed, err := a.draft.Paint(a.plane, p, b)
			if err != nil {
				a.notice(err.Error(), true)
			}
			if changed {
				a.drag.changed = true
			}
		}
	}
}

// Interpolate fast strokes in tile space. Leaving the canvas breaks
// the line so that crossing the toolbar cannot paint a diagonal gap.
func (a *MapStudio) stroke(p image.Point) {
	d := a.drag
	if d.pan {
		x, y := a.view.point(d.last)
		u, v := a.view.point(p)
		a.view.move(x-u, y-v)
		d.last = p
		return
	}
	// A small slip while marking one capital must not place a row of them.
	if a.brush.Layer == maplib.PaintStart && !d.erase && len(d.seen) != 0 {
		return
	}
	if !p.In(mapCanvas) {
		d.inside = false
		return
	}
	to := a.view.tile(p)
	if d.inside {
		delta := to.Sub(d.last)
		n := max(delta.X, -delta.X, delta.Y, -delta.Y)
		for i := 1; i < n; i++ {
			f := float64(i) / float64(n)
			a.stamp(d.last.Add(image.Pt(int(math.Round(f*float64(delta.X))), int(math.Round(f*float64(delta.Y))))))
		}
	}
	a.stamp(to)
	d.last, d.inside = to, true
}

func (a *MapStudio) sample(p image.Point) {
	m := a.draft.Maps[a.plane]
	switch {
	case slices.Contains(a.draft.Starts[a.plane], p):
		a.brush = maplib.MapBrush{Layer: maplib.PaintStart}
	case m.GetEncounter(p.X, p.Y) != nil:
		a.tab, a.brush = 1, maplib.MapBrush{Layer: maplib.PaintSite, Site: m.GetEncounter(p.X, p.Y).Type}
	case m.GetBonusTile(p.X, p.Y) != data.BonusNone:
		a.tab, a.brush = 2, maplib.MapBrush{Layer: maplib.PaintResource, Bonus: m.GetBonusTile(p.X, p.Y)}
	default:
		tile := m.GetTile(p.X, p.Y).Tile
		g := tile.TerrainType()
		if tile.IsWater() {
			g = terrain.Ocean
		}
		a.tab, a.brush = 0, maplib.MapBrush{Ground: g}
	}
}

func (a *MapStudio) Layout(int, int) (int, int) { return scale.HDWidth, scale.HDHeight }

func (a *MapStudio) Update() error {
	a.updateMap(readMapInput())
	if a.quit {
		return ebiten.Termination
	}
	return nil
}

func (a *MapStudio) updateMap(in mapInput) {
	a.tick++
	a.cursor = in.cursor
	if a.drag != nil && (in.close || (a.drag.erase && !in.rightHeld) || (!a.drag.erase && !in.held)) {
		if !in.close && in.cursor.In(mapCanvas) {
			a.stroke(in.cursor)
		}
		a.endStroke()
	}
	if in.close {
		a.request(mapQuit)
		return
	}
	if a.dialog != nil {
		a.updateMapDialog(in)
		return
	}
	if in.cursor.In(mapCanvas) {
		a.inspect = a.view.tile(in.cursor)
	}
	if a.drag != nil {
		a.stroke(in.cursor)
		return
	}
	for _, k := range in.keys {
		if in.command {
			switch k {
			case ebiten.KeyS:
				a.save(in.shift)
			case ebiten.KeyO:
				a.request(mapOpen)
			case ebiten.KeyN:
				a.request(mapNew)
			case ebiten.KeyZ:
				if in.shift {
					a.undo(1)
				} else {
					a.undo(-1)
				}
			case ebiten.KeyY:
				a.undo(1)
			}
		} else {
			switch k {
			case ebiten.KeyTab:
				a.plane = a.plane.Opposite()
			case ebiten.KeyG:
				a.grid = !a.grid
			case ebiten.KeyA:
				a.auras = !a.auras
			case ebiten.KeyDigit0:
				a.view = mapView{}
			case ebiten.KeyEqual, ebiten.KeyNumpadAdd:
				a.zoom(1)
			case ebiten.KeyMinus, ebiten.KeyNumpadSubtract:
				a.zoom(-1)
			case ebiten.KeyArrowLeft:
				a.view.move(-2, 0)
			case ebiten.KeyArrowRight:
				a.view.move(2, 0)
			case ebiten.KeyArrowUp:
				a.view.move(0, -2)
			case ebiten.KeyArrowDown:
				a.view.move(0, 2)
			}
		}
		if a.dialog != nil {
			return
		}
	}
	if !in.cursor.In(mapCanvas) {
		if in.left {
			for _, c := range a.mapButtons() {
				if !c.disabled && in.cursor.In(c.r) {
					c.click()
					return
				}
			}
		}
		return
	}
	if in.wheel != 0 && a.tick >= a.nextZoom {
		// A trackpad sends many fractional deltas for a single notch.
		if a.wheel*in.wheel < 0 {
			a.wheel = 0
		}
		a.wheel += in.wheel
		if math.Abs(a.wheel) >= .8 {
			a.view.zoomAt(in.cursor, int(math.Copysign(1, a.wheel)))
			a.wheel, a.nextZoom = 0, a.tick+4
		}
	}
	if in.left && in.alt {
		a.sample(a.view.tile(in.cursor))
	} else if in.left || in.right {
		a.info = ""
		a.drag = &mapDrag{pan: in.space && in.left, erase: in.right, last: in.cursor, seen: make(map[image.Point]bool)}
		a.stroke(in.cursor)
	}
}

func (a *MapStudio) zoom(step int) {
	a.view.zoomAt(mapCanvas.Min.Add(mapCanvas.Size().Div(2)), step)
}
