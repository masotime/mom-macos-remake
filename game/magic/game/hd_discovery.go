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

func (game *Game) discovery(yield coroutine.YieldFunc, wizard setup.WizardCustom, sp spellbook.Spell) {
	tick := 0
	a := float32(0)
	game.PushDrawer(func(dst *ebiten.Image) {
		skin.Image(dst, skin.Laboratory(), image.Rect(0, 0, 320, 200), a)
		skin.Motes(dst, image.Pt(scale.Scale(160), scale.Scale(112)), scale.Scale(100), scale.Scale(53), float64(tick), color.NRGBA{91, 199, 255, 255}, a)
		uilib.DrawHDPanel(dst, image.Rect(69, 151, 251, 196), a)
		skin.Icon(dst, skin.Wizard(int(wizard.Base)), 75, 156, 35, a)
		skin.Outline(dst, image.Rect(75, 156, 110, 191), skin.Gold, a)
		skin.Center(dst, wizard.Name+" learned", image.Rect(113, 155, 244, 169), 8.8, skin.Cream, a)
		skin.Center(dst, sp.DisplayName(), image.Rect(114, 168, 244, 188), 13, skin.Gold, a)
	})
	defer game.PopDrawer()
	for ; tick < 240; tick++ {
		a = min(1, float32(tick)/7)
		if yield() != nil {
			return
		}
		if inputmanager.DismissNotice() {
			break
		}
	}
	for n := range 7 {
		a = min(a, float32(6-n)/7)
		if yield() != nil {
			return
		}
	}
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
