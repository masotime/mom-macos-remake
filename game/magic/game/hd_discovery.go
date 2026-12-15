package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Sixty updates per second. Start the music over a short fade of the
// previous view, then yield to the book at the second blackout.
const (
	DiscoveryFade  = 14
	DiscoveryTicks = 132
)

func (game *Game) discovery(yield coroutine.YieldFunc, wizard setup.WizardCustom, sp spellbook.Spell) {
	tick := 0
	previous := game.LastDrawer()
	fade := func(dst *ebiten.Image) {
		if previous != nil {
			previous(dst)
		}
		DiscoveryBlackout(dst, tick)
	}
	if game.FullWidth() {
		game.pushFilm(fade)
	} else {
		game.PushDrawer(fade)
	}
	for ; tick < DiscoveryFade; tick++ {
		if yield() != nil || inputmanager.DismissNotice() {
			game.PopDrawer()
			return
		}
	}
	game.PopDrawer()
	game.PushDrawer(func(dst *ebiten.Image) {
		DrawDiscovery(dst, wizard.Base, wizard.FamiliarRealm(), sp, tick)
	})
	defer game.PopDrawer()
	for ; tick < DiscoveryTicks; tick++ {
		if yield() != nil {
			return
		}
		if inputmanager.DismissNotice() {
			tick = max(tick, DiscoveryTicks-9)
		}
	}
}

func DiscoveryBlackout(dst *ebiten.Image, tick int) {
	screen := image.Rect(0, 0, 1+scale.Unscale(dst.Bounds().Dx()), 1+scale.Unscale(dst.Bounds().Dy()))
	skin.Fill(dst, screen, color.NRGBA{A: 255}, float32(sceneEase(0, DiscoveryFade-1, float64(tick))))
}

func drawAugury(dst *ebiten.Image, wizard setup.WizardCustom, human bool, spell data.Enchantment, phase int, tick uint64, a float32) {
	// Keep the portal over the center of the map, leaving the sidebar visible.
	cx := int(float64(hdMapWidth) / (2 * scale.ScaleAmount))
	label := wizard.Name + " has cast"
	if human {
		label = "You have finished casting"
	}
	picture := skin.Wizard(int(wizard.Base))
	if phase == 1 {
		picture = skin.Vision(spell)
	}
	skin.Fill(dst, image.Rect(0, 0, dst.Bounds().Dx()/scale.Scale(1)+1, dst.Bounds().Dy()/scale.Scale(1)+1), color.NRGBA{2, 7, 16, 124}, 1)
	skin.Orb(dst, picture, image.Pt(cx, 86), 48, tick, a)
	skin.Motes(dst, image.Pt(scale.Scale(cx), scale.Scale(137)), scale.Scale(143), scale.Scale(92), float64(tick), skin.Gold, a)
	uilib.DrawHDPanel(dst, image.Rect(cx-91, 142, cx+91, 181), 1)
	skin.Center(dst, label, image.Rect(cx-82, 146, cx+82, 158), 9, skin.Cream, 1)
	skin.Center(dst, spell.String(), image.Rect(cx-82, 158, cx+82, 177), 13, skin.Gold, 1)
}
