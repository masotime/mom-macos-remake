package intro

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"

	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type effect struct {
	start  int // stereo sample pairs from the head of the film
	gain   float64
	pcm    []byte // little-endian stereo int16
	flybys bool
}

// Without the packaged mix, resampling a recording at its cue can stall
// the picture for a quarter second. Prepare the takes during the logos.
// Each function is safe to call early, and only Update can play a sound.
func prepareTakes(fx *lbx.LbxFile, done <-chan struct{}) map[cue]func() (effect, error) {
	takes := make(map[cue]func() (effect, error), len(sounds))
	for at := range sounds {
		takes[at] = sync.OnceValues(func() (effect, error) { return at.recording(fx) })
	}
	go func() {
		for _, load := range takes {
			select {
			case <-done:
				return
			default:
				load()
			}
		}
	}()
	return takes
}

// The live fallback and the packaged mix need the same edit within the
// last recording. Starting the unedited take on the right frame is not
// enough to put the impact on the chord.
func (at cue) recording(fx *lbx.LbxFile) (effect, error) {
	id := sounds[at]
	pcm, err := audio.SoundPCM(fx, id)
	if err != nil {
		return effect{}, fmt.Errorf("opening effect %d: %w", id, err)
	}
	gain := map[Scene]float64{
		SceneEvilWizardIntro: .80, SceneGoodWizardWalk: .90,
		SceneGoodWizardIntro: .96, SceneWorkMustStop: .79,
		SceneLightningHitsTower: .66, SceneGoodWizardCast: .74,
		SceneLightningHitsShield: .79, SceneEvilScream: .59,
	}[at.scene]
	if gain == 0 || len(pcm) < 4 || len(pcm)%4 != 0 {
		return effect{}, fmt.Errorf("bad opening effect %d at %v", id, at)
	}
	if at.scene == SceneEvilScream {
		pcm, err = finale(pcm)
		if err != nil {
			return effect{}, err
		}
	}
	return effect{at.picture() * samplesPerPicture, gain, pcm, at.scene == SceneEvilScream}, nil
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
	for s, shot := range cut.Shots {
		for i := range shot.Exposures {
			at := cue{Scene(s), i}
			if _, ok := sounds[at]; !ok {
				continue
			}
			take, err := at.recording(fx)
			if err != nil {
				return nil, err
			}
			cues = append(cues, take)
		}
	}
	// Render through the last note-off and release. A future edit cannot
	// silently truncate the score by asking for fewer pictures.
	track, err := m.RenderCue(music.SongIntro, 0)
	if err != nil {
		return nil, err
	}
	if want := pictureCount() * samplesPerPicture; len(track) != want*8 {
		return nil, fmt.Errorf("opening score has %d stereo pairs, picture requires %d", len(track)/8, want)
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
	start := func(scene Scene) float64 { return float64(cut.Shots[scene].Start) / pictureFPS }
	return .83 - .405*under(start(SceneEvilWizardIntro), start(SceneGoodWizardWalk)-.42) -
		.405*under(start(SceneGoodWizardWalk)+50./pictureFPS, start(SceneWorkMustStop)+3.68) -
		.36*under(start(SceneGoodWizardCast), start(SceneGoodWizardCast)+5.04) -
		.17*under(start(SceneLightningHitsShield)+10./pictureFPS, start(SceneLightningHitsShield)+3.3) -
		.19*under(start(SceneEvilScream)+10./pictureFPS, start(SceneFinale)+.17)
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
		tail := smooth(float64(length-1-i) / (.12 * audio.SampleRate))
		var gain float64
		if i < end {
			gain = current.gain * smooth(float64(end-1-i)/(.010*audio.SampleRate)) / 32768
			if current.flybys {
				// Ease the wind down after the scream to leave the final
				// drum roll and cymbal audible through the explosion.
				gain *= 1 - .4*smooth((float64(i-current.start)/audio.SampleRate-2.3)/1.25)
			}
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
