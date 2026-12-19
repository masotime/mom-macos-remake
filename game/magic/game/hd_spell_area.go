package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
)

// Keep horizontal coordinates in the displayed copy of the world until
// confirmation. Snapping to the canonical column would strand the outline
// on the other side of a wrapped map.
type areaPreview struct {
	target             image.Point
	tiles              image.Rectangle
	unknown            int
	roads              []image.Point
	knownCenter, ready bool
}

func (v *hdView) previewArea(name string, cam camera.Camera, w *Overworld, cursor image.Point) areaPreview {
	if !cursor.In(v.mapRect()) || v.draggingInset {
		return areaPreview{}
	}
	at := v.pick(cam, float64(cursor.X), float64(cursor.Y))
	if at.Y < 0 || at.Y >= w.Map.Height() {
		return areaPreview{}
	}
	p := areaPreview{
		target:      at,
		tiles:       terrainSpellArea(name, at.X, at.Y, w.Map.Height()),
		knownCenter: w.Fog.GetFog(w.Map.WrapX(at.X), at.Y) != data.FogTypeUnexplored,
	}
	for col := p.tiles.Min.X; col < min(p.tiles.Max.X, p.tiles.Min.X+w.Map.Width()); col++ {
		x := w.Map.WrapX(col)
		for y := p.tiles.Min.Y; y < p.tiles.Max.Y; y++ {
			if w.Fog.GetFog(x, y) == data.FogTypeUnexplored {
				p.unknown++
				continue
			}
			if name == "Enchant Road" {
				road, _ := w.Map.GetTile(x, y).Extras[maplib.ExtraKindRoad].(*maplib.ExtraRoad)
				if road != nil && !road.Enchanted {
					p.roads = append(p.roads, image.Pt(col, y))
				}
			}
		}
	}
	if name == "Earth Lore" {
		p.ready = p.unknown > 0
	} else {
		// A road in the fog must never change the targeting feedback.
		p.ready = p.knownCenter && (len(p.roads) > 0 || p.unknown > 0)
	}
	return p
}

func (v *hdView) drawAreaSpell(dst *ebiten.Image, name string, w *Overworld, cursor image.Point) {
	p := v.previewArea(name, w.Camera, w, cursor)
	edge := color.RGBA{158, 246, 175, 255}
	size, summary, hint := "14 × 12 area", "Choose an area", "Click to reveal unexplored terrain inside the frame."
	if name == "Enchant Road" {
		edge = color.RGBA{149, 222, 255, 255}
		size, hint = "5 × 5 area", "Click to enchant roads inside the frame."
	}
	if !p.tiles.Empty() {
		size = fmt.Sprintf("%d × %d area", min(w.Map.Width(), p.tiles.Dx()), p.tiles.Dy())
		switch {
		case name == "Earth Lore" && p.unknown == 0:
			summary, hint = "Already explored", "Move the frame over unexplored land or water."
		case name == "Earth Lore":
			summary = fmt.Sprintf("%d new tiles", p.unknown)
			if p.unknown == 1 {
				summary = "1 new tile"
			}
		case !p.knownCenter:
			summary, hint = "Unexplored center", "Point to a square you have explored."
		case !p.ready:
			summary, hint = "No new roads", "Choose an area with ordinary roads."
		default:
			what := "road tile"
			if p.unknown > 0 {
				what = "known " + what
				hint = "Click to enchant all roads, even those hidden by fog."
			}
			if len(p.roads) != 1 {
				what += "s"
			}
			summary = fmt.Sprintf("%d %s", len(p.roads), what)
		}
		if !p.ready {
			edge = color.RGBA{200, 176, 149, 255}
		}
		// Clip at the viewport, keeping the real edges off screen when
		// zoomed in. Thin interior marks pick out roads against busy terrain.
		view := dst.SubImage(v.mapRect()).(*ebiten.Image)
		first, last := p.tiles.Min, p.tiles.Max.Sub(image.Pt(1, 1))
		box := v.tileRect(w.Camera, first.X, first.Y).Union(v.tileRect(w.Camera, last.X, last.Y))
		fill(view, box, color.NRGBA{edge.R, edge.G, edge.B, 23})
		frame(view, box, ink, 6)
		frame(view, box.Inset(1), edge, 3)
		for _, r := range p.roads {
			cell := v.tileRect(w.Camera, r.X, r.Y).Inset(5)
			fill(view, cell, color.NRGBA{61, 169, 255, 77})
			frame(view, cell, edge, 2)
		}
		frame(view, v.tileRect(w.Camera, p.target.X, p.target.Y), gold, 3)
	}
	label(dst, summary, v.center(), 705, 39, 365, true, gold)
	label(dst, size, v.center(), 760, 31, 355, false, cream)
	v.taskText(dst, hint)
	label(dst, "Right-click to recenter.", v.center(), 1130, 28, 361, false, cream)
}
