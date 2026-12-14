package game

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// Surveying, targeting and road planning share the world projection. Only the
// sidebar contents and the actions enabled in the current mode change.
type hdMapTask struct {
	title          string
	details        func(*ebiten.Image)
	plane, confirm bool
	earthLore      bool
	canConfirm     func() bool
}

func (t *hdMapTask) ready() bool {
	return t.confirm && (t.canConfirm == nil || t.canConfirm())
}

func (v *hdView) taskCancel(dual bool) image.Rectangle {
	if dual {
		return v.action(3)
	}
	return bounds(v.center()-192, 1319, 384, 68)
}
func (t *hdMapTask) draw(dst *ebiten.Image, v *hdView) {
	label(dst, t.title, v.center(), 550, 35, 370, true, gold)
	t.details(dst)
	hdRule(dst, v.center(), 1289, 374)
	if t.confirm {
		hdButton(dst, v.action(2), "OK", t.ready(), t.ready())
	}
	hdButton(dst, v.taskCancel(t.confirm), "Cancel", false, true)
}
func (v *hdView) taskText(dst *ebiten.Image, msg string) {
	face := &text.GoTextFace{Source: font.Alegreya(), Size: 36}
	var lines []string
	line := ""
	for _, word := range strings.Fields(msg) {
		next := strings.TrimSpace(line + " " + word)
		if w, _ := text.Measure(next, face, 0); line != "" && w > 350 {
			lines = append(lines, line)
			line = word
		} else {
			line = next
		}
	}
	lines = append(lines, line)
	for i, s := range lines {
		label(dst, s, v.center(), 900+(2*i-len(lines)+1)*25, 36, 368, false, cream)
	}
}

// Keep the original command callbacks, especially the plane-specific world
// refresh and the road builder's confirmation semantics.
func (game *Game) pushTask(world *Overworld, ui *uilib.UI, task hdMapTask) {
	v := &game.hd
	if scale.HD {
		ui.MapPointer = func(x, y int) (int, int) {
			if !scale.Wide {
				return -1, -1
			}
			q := image.Pt(inputmanager.MousePosition())
			switch {
			case task.plane && q.In(v.tab(6)):
				return tabX[6], 8
			case task.ready() && q.In(v.action(2)):
				return 250, 185
			case q.In(v.taskCancel(task.confirm)):
				if task.confirm {
					return 283, 185
				}
				return 266, 185
			}
			return -1, -1
		}
	}
	game.pushMapLayer(ui, func(screen *ebiten.Image) {
		world.Camera = game.Camera
		if scale.HD {
			game.drawMapLayer(screen, world, &task, ui)
			return
		}
		world.DrawOverworld(screen, ebiten.GeoM{})
		world.DrawMinimap(screen.SubImage(game.GetMinimapRect()).(*ebiten.Image))
		ui.Draw(ui, screen)
	})
}

func (game *Game) updateTask(yield coroutine.YieldFunc, ui *uilib.UI) bool {
	game.doInputZoom(yield)
	if scale.Wide {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			return true
		}
		game.zoomControls(yield)
		game.panInset(yield)
	}
	ui.StandardUpdate()
	return false
}

func (v *hdView) loreFrame(projected camera.Camera, height int) image.Rectangle {
	area := earthLoreTiles(projected.X, projected.Y, height)
	return v.tileRect(projected, area.Min.X, area.Min.Y).Union(v.tileRect(projected, area.Max.X-1, area.Max.Y-1))
}

func loreUnknown(cam camera.Camera, w *Overworld) int {
	area := earthLoreTiles(cam.X, cam.Y, w.Map.Height())
	n := 0
	for x := area.Min.X; x < min(area.Max.X, area.Min.X+w.Map.Width()); x++ {
		for y := area.Min.Y; y < area.Max.Y; y++ {
			if w.Fog.GetFog(w.Map.WrapX(x), y) == data.FogTypeUnexplored {
				n++
			}
		}
	}
	return n
}

// An HD map can be considerably wider than the spell's reach.
// Clicking outside the frame moves it instead of confirming the old target.
func (v *hdView) confirmLore(cam camera.Camera, w *Overworld, p image.Point) bool {
	height := w.Map.Height()
	return p.In(v.loreFrame(v.project(cam, height), height)) && loreUnknown(cam, w) > 0
}

func (v *hdView) drawLoreTask(dst *ebiten.Image, n int) {
	text := fmt.Sprintf("%d new tiles", n)
	if n == 1 {
		text = "1 new tile"
	}
	if n == 0 {
		text = "Already explored"
	}
	label(dst, text, v.center(), 705, 39, 365, true, gold)
	label(dst, "14 × 12 area", v.center(), 760, 31, 355, false, cream)
	msg := "Click inside the frame to reveal it. Click outside to move it."
	if n == 0 {
		msg = "Click the map to move the frame to unexplored land or water."
	}
	v.taskText(dst, msg)
	label(dst, "Right-click to recenter anywhere.", v.center(), 1130, 28, 361, false, cream)
}
