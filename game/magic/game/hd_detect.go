package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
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

// Leave the ring around the target and the rising spell symbol clear.
// The camera can put the target in the first or last row at the poles.
func (world *Overworld) detectedUnitBox(field, tile image.Rectangle, pos data.PlanePoint, width int) image.Rectangle {
	const height = 254
	area := field.Inset(16)
	gap := tile.Dx()/2 + 16
	y := max(area.Min.Y, min((tile.Min.Y+tile.Max.Y-height)/2, area.Max.Y-height))
	right := bounds(tile.Max.X+gap, y, width, height)
	left := bounds(tile.Min.X-gap-width, y, width, height)
	if !right.In(area) {
		return left
	}
	if !left.In(area) {
		return right
	}

	// Prefer the side that covers fewer known towns and visible stacks.
	// The notice itself must never hint at an army or city obscured by fog.
	balance := 0
	count := func(x, y int) {
		dx := world.Map.XDistance(pos.X, x)
		other := tile.Add(image.Pt(dx*tile.Dx(), (y-pos.Y)*tile.Dy()))
		if other.Overlaps(right) {
			balance++
		} else if other.Overlaps(left) {
			balance--
		}
	}
	for _, town := range world.Cities {
		if world.knowsCity(town) {
			count(town.X, town.Y)
		}
	}
	for _, stack := range world.Stacks {
		count(stack.X(), stack.Y())
	}
	if balance > 0 {
		return left
	}
	return right
}

func drawDetectPointer(dst *ebiten.Image, box, tile image.Rectangle) {
	y := float32((tile.Min.Y + tile.Max.Y) / 2)
	x, dx, end := float32(box.Min.X), float32(-28), float32(tile.Max.X)
	if tile.Min.X > box.Max.X {
		x, dx, end = float32(box.Max.X), -dx, float32(tile.Min.X)
	}
	// Cross the gap reserved for the spell. Otherwise the pointer can
	// appear to indicate a landmark on the neighboring square.
	vector.StrokeLine(dst, x+dx, y, end, y, 7, ink, true)
	vector.StrokeLine(dst, x+dx, y, end, y, 3, gold, true)
	vector.FillCircle(dst, end, y, 8, ink, true)
	vector.FillCircle(dst, end, y, 5, gold, true)
	var tail vector.Path
	tail.MoveTo(x, y-21)
	tail.LineTo(x+dx, y)
	tail.LineTo(x, y+21)
	tail.Close()
	op := vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(ink)
	vector.FillPath(dst, &tail, nil, &op)
	vector.StrokeLine(dst, x, y-21, x+dx, y, 3, gold, true)
	vector.StrokeLine(dst, x, y+21, x+dx, y, 3, gold, true)
}

func (world *Overworld) drawDetectedUnit(dst *ebiten.Image, e *GameEventUnitSpell, tile image.Rectangle) {
	const fontSize = 42
	cast, target := e.Caster+" casts "+e.Spell.DisplayName(), "on "+e.Target
	face := labelFace(fontSize, false)
	w1, _ := text.Measure(cast, face, 0)
	w2, _ := text.Measure(target, face, 0)
	box := world.detectedUnitBox(dst.Bounds(), tile, e.Pos, min(850, max(580, int(max(w1, w2))+188)))
	x, y := box.Min.X, box.Min.Y
	mid := x + box.Dx()/2
	fill(dst, box.Inset(-4).Add(image.Pt(0, 5)), color.RGBA{0, 0, 0, 130})
	paint(dst, art.leather.SubImage(image.Rect(25, 250, 995, 630)).(*ebiten.Image), box)
	frame(dst, box, gold, 3)
	frame(dst, box.Inset(7), brass, 1)
	drawDetectPointer(dst, box, tile)

	paint(dst, skin.Symbol("Detect Magic"), bounds(mid-148, y+14, 48, 48))
	label(dst, "Detect Magic", mid+30, y+38, 33, 240, true, gold)
	// A town or another member of the stack may hide the actual recipient.
	portrait := skin.RosterPortrait(e.Portrait.LbxFile, e.Portrait.Index)
	badge(dst, bounds(x+22, y+69, 112, 112), portrait, brass, true)
	label(dst, cast, mid+62, y+98, fontSize, box.Dx()-168, false, cream)
	label(dst, target, mid+62, y+148, fontSize, box.Dx()-168, false, cream)
	hdRule(dst, mid, y+195, box.Dx()-48)
	label(dst, "Click or press Esc to continue", mid, y+222, 35, box.Dx()-48, false, celadon)
}
