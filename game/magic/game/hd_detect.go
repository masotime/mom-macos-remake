package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

func (e *GameEventUnitSpell) caption() string {
	return fmt.Sprintf("%s casts %s on %s", e.Caster, e.Spell.DisplayName(), e.Target)
}

func (g *Game) showDetectedUnit(yield coroutine.YieldFunc, e *GameEventUnitSpell) {
	pos := e.Pos
	scroll := &GameEventScroll{Title: "Detect Magic", Text: fmt.Sprintf("%s at (%d, %d) on %s.", e.caption(), pos.X, pos.Y, pos.Plane)}
	g.Model.ScrollEvents = append(g.Model.ScrollEvents, scroll)
	if !scale.HD {
		g.showScroll(yield, scroll.Title, scroll.Text)
		return
	}
	// The order is already resolved. Show its original square without
	// following a recall, changing the selection or granting any sight.
	plane, cam, zoom, fraction := g.Model.Plane, g.Camera, g.hd.level, g.hd.fraction
	defer func() { g.Model.Plane, g.Camera, g.hd.level, g.hd.fraction = plane, cam, zoom, fraction }()
	g.Model.Plane = pos.Plane
	g.Camera.Center(pos.X, pos.Y)
	g.Camera.SetOffset(.5, .5)
	g.hd.setZoom(camera.ZoomMax)
	g.animateMapCast(yield, pos.X, pos.Y, e.Animation, e.Spell.Sound, e.Spell.Name, nil, e)
}

func (g *Game) drawDetectedUnit(dst *ebiten.Image, e *GameEventUnitSpell, tile image.Rectangle) {
	// Cover the inactive tab strip. Even at a pole the target tile stays clear.
	bar := image.Rect(0, 0, hdMapWidth, hdMapTop)
	paint(dst, art.leather.SubImage(image.Rect(25, 630, 995, 735)).(*ebiten.Image), bar)
	frame(dst, bar, brass, 3)
	frame(dst, bar.Inset(6), brass, 1)
	paint(dst, skin.Symbol("Detect Magic"), bounds(21, 10, 70, 70))
	label(dst, "Detect Magic", 234, 45, 33, 267, true, gold)
	label(dst, e.caption(), 1090, 45, 42, 1380, false, cream)
	label(dst, "Click or Esc", 1930, 45, 32, 275, false, celadon)
	size := tile.Dy() - 4
	center := tile.Min.Add(tile.Max).Div(2)
	drawSelectionBorder(dst.SubImage(g.hd.mapRect()).(*ebiten.Image), bounds(center.X-size/2, center.Y-size/2, size, size), g.Counter)
}
