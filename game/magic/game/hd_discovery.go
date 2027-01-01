package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Cue 40 runs at 120 XMI ticks per second. The final harp run begins
// around 629, the brass peaks at 798 and the upward sweep ends at 850.
// Keep all visual times relative to the start of the music, including
// the fade out of the previous view.
const (
	DiscoveryFade  = 14
	DiscoveryClimb = 315
	DiscoveryPeak  = 399
	DiscoveryTicks = 425
	DiscoveryBlend = 14
)

// DiscoverySkip keeps the lab moving from its current pose while the
// score crossfades into the resolution. A zero value plays the full film.
type DiscoverySkip struct {
	offset  int
	fromMap bool
}

func (s *DiscoverySkip) Advance(cue *music.CuePlayer, tick int, skip bool) int {
	if !skip || s.offset != 0 || tick >= DiscoveryTicks-DiscoveryBlend {
		return cue.NextFrame(tick)
	}
	dest := cue.SkipTo(tick, DiscoveryTicks, DiscoveryBlend)
	s.offset = dest - tick
	s.fromMap = tick < DiscoveryFade
	return dest
}

func (s DiscoverySkip) pose(tick int) int {
	return tick - s.offset
}

func discoveryClock(cue *music.CuePlayer) spellbook.InscriptionClock {
	if cue == nil {
		return nil
	}
	return func(tick int) int {
		return cue.NextFrame(DiscoveryTicks+tick) - DiscoveryTicks
	}
}

func (game *Game) discovery(yield coroutine.YieldFunc, lab *Laboratory, sp spellbook.Spell, cue *music.CuePlayer) {
	var skip DiscoverySkip
	tick := 0
	previous := game.LastDrawer()
	fade := func(dst *ebiten.Image) {
		if previous != nil {
			previous(dst)
		}
		DiscoveryBlackout(dst, skip.pose(tick))
	}
	if game.FullWidth() {
		game.pushFilm(fade)
	} else {
		game.PushDrawer(fade)
	}
	// Skipping during the first fade should never flash the laboratory.
	for tick < DiscoveryFade || (skip.fromMap && tick < DiscoveryTicks) {
		if yield() != nil {
			game.PopDrawer()
			return
		}
		tick = skip.Advance(cue, tick, inputmanager.DismissNotice())
	}
	game.PopDrawer()
	if tick >= DiscoveryTicks {
		return
	}
	game.PushDrawer(func(dst *ebiten.Image) {
		lab.Draw(dst, skip, sp, tick)
	})
	defer game.PopDrawer()
	for tick < DiscoveryTicks {
		if yield() != nil {
			return
		}
		tick = skip.Advance(cue, tick, inputmanager.DismissNotice())
	}
}

func DiscoveryBlackout(dst *ebiten.Image, tick int) {
	screen := image.Rect(0, 0, 1+scale.Unscale(dst.Bounds().Dx()), 1+scale.Unscale(dst.Bounds().Dy()))
	skin.Fill(dst, screen, color.NRGBA{A: 255}, float32(sceneEase(0, DiscoveryFade-1, float64(tick))))
}

func drawAugury(dst *ebiten.Image, face *cinema.Actor, wizard setup.WizardCustom, human bool, spell data.Enchantment, phase int, tick uint64, a float32) {
	// Keep the portal over the center of the map, leaving the sidebar visible.
	cx := int(float64(hdMapWidth) / (2 * scale.ScaleAmount))
	label := wizard.Name + " has cast"
	if human {
		label = "You have finished casting"
	}
	skin.Fill(dst, image.Rect(0, 0, dst.Bounds().Dx()/scale.Scale(1)+1, dst.Bounds().Dy()/scale.Scale(1)+1), color.NRGBA{2, 7, 16, 124}, 1)
	center := image.Pt(cx, 86)
	if phase == 0 && face != nil {
		picture, _, _ := face.At(int(tick))
		skin.OrbMotes(dst, float64(cx), 86, 48, float64(tick), a)
		skin.Orb(dst, picture, center, 48, tick, a)
	} else {
		skin.Orb(dst, skin.Vision(spell), center, 48, tick, a)
		skin.Motes(dst, image.Pt(scale.Scale(cx), scale.Scale(137)), scale.Scale(143), scale.Scale(92), float64(tick), skin.Gold, a)
	}
	uilib.DrawHDPanel(dst, image.Rect(cx-91, 142, cx+91, 181), 1)
	skin.Center(dst, label, image.Rect(cx-82, 146, cx+82, 158), 9, skin.Cream, 1)
	skin.Center(dst, spell.String(), image.Rect(cx-82, 158, cx+82, 177), 13, skin.Gold, 1)
}
