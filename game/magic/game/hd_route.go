package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

func (v *hdView) travelControls(stack *player.UnitStack) (capital, stop image.Rectangle) {
	r := v.capital()
	if stack == nil || len(stack.CurrentPath) == 0 {
		return r, image.Rectangle{}
	}
	capital, stop = r, r
	capital.Max.X = v.center() - 5
	stop.Min.X = v.center() + 5
	return
}

func (game *Game) confirmRoute(yield coroutine.YieldFunc, order travelOrder) bool {
	v := &game.hd
	v.pending = &order
	defer func() { v.pending = nil }()
	for yield() == nil {
		game.Counter++
		q := image.Pt(inputmanager.MousePosition())
		click := inputmanager.LeftClick()
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inputmanager.RightClick() || click && q.In(v.action(2)) {
			return false
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || click && q.In(v.action(3)) {
			return true
		}
	}
	return false
}

var routeLater = color.RGBA{118, 232, 226, 255}
var routeToday = color.RGBA{255, 211, 99, 255}

func tileCount(n int) string {
	if n == 1 {
		return "1 tile"
	}
	return fmt.Sprintf("%d tiles", n)
}

func (v *hdView) drawOrder(screen *ebiten.Image, arrival int) {
	order := v.pending
	x := v.center()
	target := order.path[len(order.path)-1]
	title, action, hint := "Confirm route", "Move", "Enter to move"
	if order.attack {
		title, action, hint = "Confirm attack", "Attack", "Enter to attack"
	}
	label(screen, title, x, 469, 42, 376, true, gold)
	stack := order.party
	leader := stack.Leader()
	n := stack.Size()
	size := min(144, 250/((n+2)/3), 366/min(n, 3))
	i := 0
	for _, u := range stack.Units() {
		row := i / 3
		left := x - size*min(3, n-3*row)/2
		top := 653 - size*((n+2)/3)/2
		badge(screen, bounds(left+(i%3)*size+3, top+row*size+3, size-6, size-6), unitPortrait(u), u.GetBanner().Color(), true)
		i++
	}
	group := units.DisplayName(leader)
	if n > 1 {
		group = fmt.Sprintf("%d units", n)
	}
	label(screen, group, x, 816, 34, 366, true, cream)
	label(screen, fmt.Sprintf("%s   (%d, %d)", order.destination, target.X, target.Y), x, 876, 29, 366, false, celadon)
	hdRule(screen, x, 929, 342)
	steps := len(order.path)
	duration := fmt.Sprintf("%d turns", order.turns)
	if order.turns == 1 {
		duration = "1 turn"
	}
	label(screen, tileCount(steps)+"   ·   "+duration, x, 987, 36, 366, true, cream)
	for i, row := range []struct {
		name  string
		value int
		tint  color.RGBA
	}{
		{"This turn", order.today, routeToday},
		{"Later turns", steps - order.today, routeLater},
	} {
		y := 1050 + 54*i
		vector.StrokeLine(screen, float32(x-149), float32(y), float32(x-113), float32(y), 4, row.tint, true)
		vector.FillCircle(screen, float32(x-131), float32(y), 8, row.tint, true)
		label(screen, row.name, x-28, y, 29, 154, false, row.tint)
		label(screen, tileCount(row.value), x+115, y, 27, 120, false, cream)
	}
	if order.crowded {
		label(screen, "Full now  ·  Recheck on arrival", x, 1170, 25, 376, false, gold)
	} else if order.uncertain {
		label(screen, "Unexplored terrain · Estimate", x, 1170, 25, 376, false, celadon)
	} else if order.turns == 1 {
		label(screen, "Expected arrival this turn", x, 1170, 26, 376, false, celadon)
	} else {
		label(screen, fmt.Sprintf("Expected arrival   ·   Turn %d", arrival), x, 1170, 26, 376, false, celadon)
	}
	hdRule(screen, x, 1221, 342)
	label(screen, "Esc to cancel   ·   "+hint, x, 1266, 23, 372, false, celadon)
	hdButton(screen, v.action(2), "Cancel", false, true)
	hdButton(screen, v.action(3), action, true, true)
}

// Unwrap each segment relative to its end so a seam crossing never draws
// a line across the entire map. The world target clips to the map viewport.
func (v *hdView) drawRoute(world *Overworld) {
	stack := world.SelectedStack
	if stack == nil || stack.IsEmpty() {
		return
	}
	path := stack.CurrentPath
	today := 0
	if v.pending != nil {
		path, today = v.pending.path, v.pending.today
	} else if world.ShowAnimation {
		// The engine trims CurrentPath only when the whole movement finishes.
		for i, p := range path {
			if p == image.Pt(stack.X(), stack.Y()) {
				path = path[i+1:]
				break
			}
		}
	}
	if len(path) == 0 {
		return
	}
	m, cam := world.Map, world.Camera
	_, h := v.tileSize(cam)
	radius := float32(max(6, min(12, h*.12)))
	center := func(x, y int) (float32, float32) {
		r := v.tileRect(cam, x, y)
		return float32(r.Min.X+r.Max.X) / 2, float32(r.Min.Y+r.Max.Y)/2 - hdMapTop
	}
	// A sufficiently wide view can show multiple copies of a tile.
	start := int(cam.GetZoomedX()) - 2
	end := start + int(float64(cam.SizeX)/cam.GetZoom()) + 5
	prev := image.Pt(stack.X(), stack.Y())
	for i, p := range path {
		tint := routeLater
		if i < today {
			tint = routeToday
		}
		dx := m.XDistance(prev.X, p.X)
		for x := start + m.WrapX(p.X-start); x <= end; x += m.Width() {
			a, b := center(x-dx, prev.Y)
			c, d := center(x, p.Y)
			if absHD(dx) <= 1 && absHD(p.Y-prev.Y) <= 1 {
				// Leave the selected portrait and the preceding marker visible.
				inset := float32(.09)
				if i == 0 {
					inset = .34
				}
				a, b = a+(c-a)*inset, b+(d-b)*inset
				vector.StrokeLine(v.world, a, b, c, d, radius*.90, ink, true)
				vector.StrokeLine(v.world, a, b, c, d, radius*.46, tint, true)
			}
			vector.FillCircle(v.world, c, d, radius, ink, true)
			vector.FillCircle(v.world, c, d, radius*.68, tint, true)
			if i == len(path)-1 {
				vector.StrokeCircle(v.world, c, d, radius*2.14, radius*.86, ink, true)
				vector.StrokeCircle(v.world, c, d, radius*2.14, radius*.48, routeToday, true)
				vector.FillCircle(v.world, c, d, radius*.68, routeToday, true)
			}
		}
		prev = p
	}
}
