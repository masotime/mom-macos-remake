package intro

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/music"
)

// Lengths of the thirteen shots in 1/6 s exposures. TestGOGOpening checks
// this edit against the local English archive. The new film has five
// pictures per exposure but retains the original dialogue boundaries.
var exposures = [...]int{15, 12, 30, 18, 25, 32, 24, 32, 30, 37, 30, 13, 32}

const samplesPerExposure = audio.SampleRate / 6

func exposure(scene Scene, index int) int {
	for _, count := range exposures[:scene] {
		index += count
	}
	return index
}

type effect struct {
	start int // stereo sample pairs from the head of the film
	gain  float64
	pcm   []byte // little-endian stereo int16
}

// Soundtrack renders the private voices, effects and XMI score to the same
// stereo float32 format as the game mixer. The preview export and the Mac
// player use this exact mix. No recordings are stored in the picture file.
func Soundtrack(m *music.Music) ([]byte, error) {
	fx, err := m.Cache.GetLbxFile("soundfx.lbx")
	if err != nil {
		return nil, err
	}
	var cues []effect
	for s, count := range exposures {
		for i := range count {
			at := cue{Scene(s), i}
			id, ok := sounds[at]
			if !ok {
				continue
			}
			pcm, err := audio.SoundPCM(fx, id)
			if err != nil {
				return nil, fmt.Errorf("opening effect %d: %w", id, err)
			}
			gain := map[Scene]float64{
				SceneEvilWizardIntro: .80, SceneGoodWizardWalk: .90,
				SceneGoodWizardIntro: .96, SceneWorkMustStop: .79,
				SceneLightningHitsTower: .66, SceneGoodWizardCast: .74,
				SceneLightningHitsShield: .79, SceneEvilScream: .59,
			}[at.scene]
			if gain == 0 || len(pcm) < 4 || len(pcm)%4 != 0 {
				return nil, fmt.Errorf("bad opening effect %d at %v", id, at)
			}
			cues = append(cues, effect{exposure(at.scene, at.index) * samplesPerExposure, gain, pcm})
		}
	}
	track, err := m.RenderCue(music.SongIntro, exposure(SceneFinale+1, 0)*DefaultAnimationSpeed)
	if err != nil {
		return nil, err
	}
	mix(track, cues)
	return track, nil
}

func smooth(v float64) float64 {
	v = min(1., max(0., v))
	return v * v * (3 - 2*v)
}

// Lower the score smoothly around the dialogue, incantation, ward and
// scream. Let the orchestra come back up for the three closing throws.
func scoreLevel(t float64) float64 {
	under := func(a, b float64) float64 {
		return smooth((t-a+.32)/.32) * smooth((b+.56-t)/.56)
	}
	return .83 - .405*under(12.5, 30.1) - .30*under(36+1./3, 40.95) -
		.24*under(42+5./6, 45.7) - .19*under(47+5./6, 49.8)
}

func mix(track []byte, cues []effect) {
	order := binary.LittleEndian
	length := len(track) / 8
	// Keep one voice/effect channel, as in the game. Ramp out any tail
	// that would be cut by a new cue, particularly the repeated thunder.
	var current effect
	end := 0
	peak := 0.
	for i := range length {
		if len(cues) > 0 && i == cues[0].start {
			current, cues = cues[0], cues[1:]
			end = min(length, i+len(current.pcm)/4)
			if len(cues) > 0 {
				end = min(end, cues[0].start)
			}
		}
		t := float64(i) / audio.SampleRate
		bed := scoreLevel(t)
		tail := smooth(float64(length-1-i) / (.26 * audio.SampleRate))
		var gain float64
		if i < end {
			gain = current.gain * smooth(float64(end-1-i)/(.010*audio.SampleRate)) / 32768
		}
		for ch := range 2 {
			dst := track[i*8+4*ch:]
			value := float64(math.Float32frombits(order.Uint32(dst))) * bed
			if i < end {
				p := current.pcm[(i-current.start)*4+2*ch:]
				value += float64(int16(order.Uint16(p))) * gain
			}
			value *= tail
			peak = max(peak, math.Abs(value))
			order.PutUint32(dst, math.Float32bits(float32(value)))
		}
	}
	// A single linked gain keeps dynamics, stereo balance and headroom
	// for the AAC preview without hard clipping the recorded peaks.
	if peak > .88 {
		scale := float32(.88 / peak)
		for i := 0; i < len(track); i += 4 {
			value := math.Float32frombits(order.Uint32(track[i:]))
			order.PutUint32(track[i:], math.Float32bits(value*scale))
		}
	}
}
