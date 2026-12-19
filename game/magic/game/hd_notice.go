package game

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

const reportRows = 11

var (
	reportBack  = image.Rect(58, 159, 104, 175)
	reportNext  = image.Rect(111, 159, 157, 175)
	reportClose = image.Rect(210, 159, 262, 175)
)

// Show the explored landing square while the warning is up. Keep the army,
// active orders and live sight on the source plane throughout.
func (game *Game) showFailedLanding(yield coroutine.YieldFunc, x, y int, reason landingFailure) {
	source := game.Model.Plane
	game.Model.Plane = source.Opposite()
	defer func() { game.Model.Plane = source }()
	title := fmt.Sprintf("Plane Shift failed  ·  %s (%d, %d)", game.Model.Plane, x, y)
	top := 145
	if y >= game.Model.CurrentMap().Height()/2 {
		top = 23
	}
	game.hdNotice(yield, 1, func(dst *ebiten.Image, _ int, a float32) {
		ui.DrawHDPanel(dst, image.Rect(28, top, 264, top+43), a)
		skin.Center(dst, title, image.Rect(36, top+4, 256, top+17), 9, skin.Gold, a)
		skin.Center(dst, reason.Error(), image.Rect(36, top+17, 256, top+29), 7.5, skin.Cream, a)
		skin.Center(dst, "Click or Esc to return", image.Rect(36, top+29, 256, top+38), 6, skin.Gold, a)
	})
}

func reportPages(lines int) int { return max(1, (lines+reportRows-1)/reportRows) }

func (game *Game) hdReport(yield coroutine.YieldFunc, title, body string) {
	if title == "" {
		title = "Turn report"
	}
	lines := skin.Lines(body, 200, 8)
	pages := reportPages(len(lines))
	game.hdNotice(yield, pages, func(dst *ebiten.Image, page int, a float32) {
		if pages == 1 {
			ui.DrawHDMessage(dst, title, body, a)
			return
		}
		ui.DrawHDHelpPanel(dst, image.Rect(37, 6, 283, 194), a)
		skin.Center(dst, title, image.Rect(56, 17, 264, 35), 11, skin.Ink, a)
		skin.Line(dst, 57, 36, 206, a)
		first := page * reportRows
		for i, line := range lines[first:min(len(lines), first+reportRows)] {
			y := 41 + 10*i
			skin.Text(dst, line, image.Rect(59, y, 261, y+10), 8, skin.Ink, a)
		}
		skin.Line(dst, 57, 153, 206, a)
		if page > 0 {
			ui.DrawHDButton(dst, reportBack, "Back", false, a)
		}
		if page+1 < pages {
			ui.DrawHDButton(dst, reportNext, "Next", false, a)
		}
		skin.Center(dst, fmt.Sprintf("%d / %d", page+1, pages), image.Rect(159, 159, 208, 175), 8, skin.Ink, a)
		ui.DrawHDButton(dst, reportClose, "Close", false, a)
	})
}

type reportInput struct {
	point                               image.Point
	click, accept, back, forward, close bool
}

// Advance within a multi-page notice. A click anywhere else retains the
// short report's click-to-continue gesture. Panning keys stop at the ends.
func advanceReport(page, pages int, in reportInput) (int, bool) {
	switch {
	case in.close || (in.click && pages > 1 && in.point.In(reportClose)):
		return page, true
	case in.back || (in.click && page > 0 && in.point.In(reportBack)):
		return max(0, page-1), false
	case in.click || in.accept:
		if page+1 == pages {
			return page, true
		}
		return page + 1, false
	case in.forward:
		return min(pages-1, page+1), false
	}
	return page, false
}

// HD reports, construction and promotions all have their own painted
// panels. Do not wait for an invisible bitmap scroll to close.
func (game *Game) hdNotice(yield coroutine.YieldFunc, pages int, draw func(*ebiten.Image, int, float32)) {
	const fade = 7
	page, opacity := 0, 0
	old := game.LastDrawer()
	game.PushDrawer(func(dst *ebiten.Image) {
		old(dst)
		draw(dst, page, float32(opacity)/fade)
	})
	defer game.PopDrawer()
	// Absorb the input which caused the event. Yielding can be cancelled
	// when switching games, including during a fade.
	if yield() != nil {
		return
	}
	key := inpututil.IsKeyJustPressed
	for {
		game.Counter++
		opacity = min(fade, opacity+1)
		var done bool
		page, done = advanceReport(page, pages, reportInput{
			point:   image.Pt(scale.Unscale2(inputmanager.MousePosition())),
			click:   inputmanager.LeftClick(),
			accept:  key(ebiten.KeySpace) || key(ebiten.KeyEnter),
			back:    key(ebiten.KeyLeft) || key(ebiten.KeyPageUp),
			forward: key(ebiten.KeyRight) || key(ebiten.KeyPageDown),
			close:   key(ebiten.KeyEscape) || inputmanager.RightClick(),
		})
		if done {
			break
		}
		if yield() != nil {
			return
		}
	}
	for opacity > 0 {
		game.Counter++
		opacity--
		if yield() != nil {
			return
		}
	}
}
