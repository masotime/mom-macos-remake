package game

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// The world draws only HUD layer zero in wide mode. A post-combat notice
// must claim a modal layer for both rendering and mouse input.
func (game *Game) raisedCompany(yield coroutine.YieldFunc, raised []*combat.ArmyUnit) {
	if len(raised) == 0 {
		return
	}
	quit, cancel := context.WithCancel(context.Background())
	defer cancel()
	group := uilib.MakeGroup()
	fade := group.MakeFadeIn(7)
	closing := false
	caption := fmt.Sprintf("%d companies have risen from the dead.", len(raised))
	if len(raised) == 1 {
		caption = "One company has risen from the dead."
	}
	dismiss := func(_ *uilib.UIElement) {
		if !closing {
			closing = true
			fade = group.MakeFadeOut(7)
			group.AddDelay(7, cancel)
		}
	}
	group.AddElement(&uilib.UIElement{
		Layer: 1, Rect: image.Rect(0, 0, 320, 200),
		LeftClick: dismiss, Escape: dismiss,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			a := fade()
			skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{0, 5, 12, 133}, a)
			uilib.DrawHDPanel(dst, image.Rect(36, 24, 284, 176), a)
			skin.Center(dst, "The dead rise", image.Rect(43, 32, 277, 51), 13, skin.Gold, a)
			skin.Line(dst, 55, 55, 210, a)
			// Keep a readable name column even after a full army falls.
			rows := (len(raised) + 4) / 5
			columns := (len(raised) + rows - 1) / rows
			step, height := min(55, 225/columns), 72/rows
			size := min(44, step-5, height-12)
			for i, u := range raised {
				col, row := i%columns, i/columns
				count := min(columns, len(raised)-row*columns)
				x := 160 + ((2*col+1-count)*step)/2
				cy := 56 + row*height + (height-12)/2
				baseline := cy + size/2 + 2
				progress := min(1, math.Max(0, (float64(group.Counter)-float64(i)*4)/42))
				sy := cy + int(float64(min(17, size/3))*(1-progress)*(1-progress))
				box := image.Rect(x-size/2, sy-size/2, x+(size+1)/2, sy+(size+1)/2)
				glow := a * float32(math.Min(1, 2*progress))
				skin.Image(dst, skin.UnitPortrait(u.Unit), box, glow)
				skin.Outline(dst, box, skin.Brass, glow)
				skin.Motes(dst, image.Pt(scale.Scale(x), scale.Scale(baseline)), scale.Scale(step), scale.Scale(size), float64(group.Counter), color.NRGBA{74, 241, 176, 255}, glow)
				skin.Center(dst, units.DisplayName(u.Unit), image.Rect(x-step/2+1, baseline, x+step/2-1, baseline+10), 7.1, skin.Cream, glow)
			}
			skin.Center(dst, caption, image.Rect(48, 129, 272, 144), 8.5, skin.Cream, a)
			skin.Center(dst, "Click or Esc to continue", image.Rect(65, 151, 255, 164), 7.5, skin.Quiet, a)
		},
	})
	game.doRunUI(yield, group, quit)
}
