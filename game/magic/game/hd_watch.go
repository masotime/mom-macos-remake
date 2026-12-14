package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

const minWatchSpeed, maxWatchSpeed = 5, 2000

func (v *hdView) watchTrack() image.Rectangle {
	return bounds(v.center()-165, 1152, 330, 54)
}

func watchSpeedAt(track image.Rectangle, x int) int {
	offset := min(max(0, x-track.Min.X), track.Dx()-1)
	return minWatchSpeed + (offset*(maxWatchSpeed-minWatchSpeed)+(track.Dx()-1)/2)/(track.Dx()-1)
}

// Spectating uses the same map, inset and camera as the campaign, with its
// own hit regions in framebuffer pixels. No player orders may pass through.
func (game *Game) hdWatchUI() *ui.UI {
	v := &game.hd
	cx := v.center()
	watch := &ui.UI{Cache: game.Cache, Draw: func(u *ui.UI, dst *ebiten.Image) { u.StandardDraw(dst) }}
	watch.MapPointer = func(_, _ int) (int, int) {
		if !scale.Wide {
			return -1, -1
		}
		return inputmanager.MousePosition()
	}
	watch.SetElementsFromArray(nil)
	index := 0
	for _, p := range game.Model.Players {
		if p.Admin || p.IsHuman() || p.Defeated || p.GetBanner() == data.BannerBrown {
			continue
		}
		r := bounds(cx-190, 488+index*132, 380, 122)
		index++
		watch.AddElement(&ui.UIElement{Rect: r,
			LeftClick: func(*ui.UIElement) {
				if fort := p.FindFortressCity(); fort != nil {
					select {
					case game.Events <- &GameEventMoveCamera{Plane: fort.Plane, X: fort.X, Y: fort.Y}:
					default:
					}
				}
			},
			Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
				active := game.Model.CurrentPlayer >= 0 && game.Model.CurrentPlayer < len(game.Model.Players) && game.Model.Players[game.Model.CurrentPlayer] == p
				if active || scale.Wide && image.Pt(inputmanager.MousePosition()).In(r) {
					fill(dst, r, skin.Selected)
				} else {
					fill(dst, r, ink)
				}
				frame(dst, r, brass, 2)
				if active {
					frame(dst, r, gold, 4)
				}
				badge(dst, r.Inset(9).Intersect(bounds(r.Min.X+9, r.Min.Y+9, 104, 104)), skin.Wizard(int(p.Wizard.Base)), p.GetBanner().Color(), true)
				name := "Banished"
				if c := p.FindFortressCity(); c != nil {
					name = c.Name
				}
				label(dst, p.Wizard.Name, cx+57, r.Min.Y+39, 36, 236, true, gold)
				label(dst, name, cx+57, r.Min.Y+82, 31, 236, false, cream)
			},
		})
	}
	track := v.watchTrack()
	adjust := func() {
		x, _ := inputmanager.MousePosition()
		game.watchSpeed = watchSpeedAt(track, x)
		ebiten.SetTPS(game.watchSpeed)
	}
	dragging := false
	watch.AddElement(&ui.UIElement{
		Rect:      track,
		LeftClick: func(*ui.UIElement) { dragging = true; adjust() },
		Inside: func(*ui.UIElement, int, int) {
			if dragging {
				adjust()
			}
		},
		LeftClickRelease: func(*ui.UIElement) { dragging = false },
	})
	for i := range 2 {
		rect := bounds(cx-191+i*196, 1260, 186, 75)
		watch.AddElement(&ui.UIElement{
			Rect: rect,
			LeftClickRelease: func(*ui.UIElement) {
				if i == 1 {
					game.Model.SwitchPlane()
					return
				}
				select {
				case game.Events <- &GameEventPauseWatchMode{}:
				default:
				}
			},
			Draw: func(_ *ui.UIElement, dst *ebiten.Image) {
				title := "Pause"
				if game.WatchModePaused {
					title = "Resume"
				}
				if i == 1 {
					title = "Plane"
				}
				hdButton(dst, rect, title, i == 0, true)
			},
		})
	}
	return watch
}

func (game *Game) drawWatch(dst *ebiten.Image, world *Overworld) {
	v := &game.hd
	bar := bounds(0, 0, hdMapWidth, hdMapTop)
	paint(dst, art.leather.SubImage(image.Rect(25, 630, 995, 735)).(*ebiten.Image), bar)
	frame(dst, bar, brass, 3)
	frame(dst, bar.Inset(7), brass, 1)
	paint(dst, art.ui[2], bounds(38, 16, 55, 55))
	label(dst, "Spectator", 237, 45, 37, 254, true, gold)
	label(dst, "Right-click to pan     ·     Space to pause     ·     P to switch planes", hdMapWidth/2, 45, 33, 1130, false, cream)
	label(dst, "Esc to leave", hdMapWidth-194, 45, 33, 298, false, celadon)
	panel := image.Rect(hdMapWidth, 0, scale.HDWidth, scale.HDHeight)
	paint(dst, art.leather, panel)
	cx := v.center()
	label(dst, game.Model.Plane.String(), cx, 49, 42, 315, true, gold)
	status := "Watching"
	if game.WatchModePaused {
		status = "Paused"
	}
	label(dst, fmt.Sprintf("%s   ·   Turn %d", status, game.Model.TurnNumber+1), cx, 92, 29, 354, false, cream)
	v.drawInset(dst, world)
	hdButton(dst, v.minus(), "−", false, v.zoomLevel() > hdMinZoom)
	hdButton(dst, v.plus(), "+", false, v.zoomLevel() < camera.ZoomMax)
	label(dst, v.sizeLabel()+"   ·   V", cx, 378, 31, 237, false, celadon)
	hdRule(dst, cx, 424, 378)
	label(dst, "Fortresses", cx, 455, 34, 344, true, gold)
	hdRule(dst, cx, 1070, 378)
	label(dst, fmt.Sprintf("Speed   ·   %d ticks/s", game.watchSpeed), cx, 1120, 35, 375, false, cream)
	track := v.watchTrack()
	offset := (game.watchSpeed - minWatchSpeed) * (track.Dx() - 1) / (maxWatchSpeed - minWatchSpeed)
	x, y := float32(track.Min.X+offset), float32(track.Min.Y+track.Dy()/2)
	fill(dst, bounds(track.Min.X, int(y)-5, track.Dx(), 10), ink)
	frame(dst, bounds(track.Min.X, int(y)-7, track.Dx(), 14), brass, 2)
	fill(dst, bounds(track.Min.X, int(y)-3, offset, 6), gold)
	vector.FillCircle(dst, x, y, 17, gold, true)
	vector.FillCircle(dst, x, y, 13, color.RGBA{6, 95, 104, 255}, true)
	vector.FillCircle(dst, x-3, y-4, 5, celadon, true)
	label(dst, "5", track.Min.X, 1223, 26, 45, false, celadon)
	label(dst, "2000", track.Max.X, 1223, 26, 75, false, celadon)
	label(dst, "Select a wizard to visit their fortress", cx, 1370, 26, 378, false, cream)
	game.WatchUI.StandardDraw(dst)
}
