package diplomacy

import (
	"image"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

// Preview holds one stock wizard's audience assets without opening a
// negotiation, rolling any dice or needing a campaign. Its caller owns the
// playback clock so that seeking the recording also seeks the portrait.
type Preview struct {
	wizard setup.WizardSlot
	bank   *voiceBank
	actor  speaker
	opened bool
}

func (p *Preview) Close() {
	if p.bank != nil {
		p.bank.Close()
	}
	p.actor.close()
	*p = Preview{}
}

// Load returns the game's stereo PCM and whether the named performance
// was found. A missing or damaged bank still allows visual inspection.
func (p *Preview) Load(base fs.FS, wizard setup.WizardSlot, player string, line dialogue.Line) ([]byte, bool) {
	if p.wizard.Name == "" || p.wizard.Base != wizard.Base {
		p.Close()
		p.wizard = wizard
		p.bank = openVoiceBank(base, wizard.Base)
	}
	raw, named := p.bank.take(line, stockName(player))
	take := decodeReply(wizard.Base, raw)
	p.actor.speech = playback{frames: take.motion}
	return take.pcm, named
}

// Draw uses the campaign's reply gesture and caption layout. The portrait
// is already visible on frame zero, even when paused before the first word.
func (p *Preview) Draw(dst *ebiten.Image, tick uint64, title, detail, hint string) {
	const start = 14
	if !p.opened {
		p.actor.open(p.wizard.Base)
		p.actor.answer(start)
		p.opened = true
	}
	p.actor.speech.tick = tick
	drawChamber(dst, &p.actor, p.wizard.Base, p.wizard.Name, start+tick, tick)
	skin.Center(dst, detail, image.Rect(62, 102, 258, 115), 8.2, skin.Cream, 1)
	ui.DrawHDPanel(dst, image.Rect(0, 116, 320, 200), 1)
	drawSpeech(dst, title, hint)
}
