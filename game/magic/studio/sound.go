package studio

import (
	"encoding/binary"
	"math"
	"time"

	audiolib "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/music"
)

const frameBytes = 8 * audio.SampleRate / 60

type score struct {
	music *music.Music
	cues  map[music.Song][]byte
}

func (s *Stage) musicClip(song music.Song) ([]byte, error) {
	if s.sound.music == nil {
		s.sound.music = music.MakeMusic(s.cache)
		s.sound.cues = make(map[music.Song][]byte)
	}
	buf := s.sound.cues[song]
	count := s.length * frameBytes
	if len(buf) < count {
		var err error
		buf, err = s.sound.music.RenderCue(song, max(s.length, 420))
		if err != nil {
			return nil, err
		}
		s.sound.cues[song] = buf
	}
	// After the last image the live game has a naming prompt or an
	// interactive page. Soften the loop boundary in a finite preview.
	out := make([]byte, count)
	copy(out, buf)
	const fade = frameBytes * 9
	for i := max(0, count-fade); i < count; i += 4 {
		x := math.Float32frombits(binary.LittleEndian.Uint32(out[i:]))
		binary.LittleEndian.PutUint32(out[i:], math.Float32bits(x*float32(count-i)/fade))
	}
	return out, nil
}

// Soundtrack returns interleaved stereo f32 at 44.1 kHz, one sample-accurate
// buffer for the complete take. A silent action returns nil.
func (s *Stage) Soundtrack() ([]byte, error) {
	t := s.take
	switch t.Scene {
	case Discovery:
		return s.musicClip(music.SongLearnSpell)
	case Outpost:
		return s.musicClip(music.SongNewOutpost)
	}
	name := "soundfx.lbx"
	var index, start int
	switch t.View.Motion {
	case combat.Walk:
		index = t.Actor.MovementSound.LbxIndex()
	case combat.Strike:
		name, index, start = "cmbtsnd.lbx", t.Actor.AttackSound.LbxIndex(), 9
	case combat.Guard:
		name, index, start = "cmbtsnd.lbx", t.Target.AttackSound.LbxIndex(), 9
	case combat.Shoot:
		index, start = t.Actor.RangeAttackSound.LbxIndex(), 19
	default:
		return nil, nil
	}
	if index < 0 {
		return nil, nil
	}
	lb, err := s.cache.GetLbxFile(name)
	if err != nil {
		return nil, err
	}
	pcm, err := audio.SoundPCM(lb, index)
	if err != nil || len(pcm) < 4 {
		return nil, err
	}
	out := make([]byte, s.length*frameBytes)
	for i := start * frameBytes; i < len(out); i += 4 {
		offset := (i - start*frameBytes) / 2
		if offset >= len(pcm) && t.View.Motion != combat.Walk {
			break
		}
		sample := int16(binary.LittleEndian.Uint16(pcm[offset%len(pcm):]))
		binary.LittleEndian.PutUint32(out[i:], math.Float32bits(float32(sample)/32768))
	}
	return out, nil
}

type monitor struct {
	player *audiolib.Player
	err    error
}

func (m *monitor) close() {
	if m.player != nil {
		m.player.Close()
		m.player = nil
	}
	m.err = nil
}

func (m *monitor) sync(s *Stage, tick int, active bool) {
	if audio.Context == nil {
		return
	}
	if !active {
		if m.player != nil {
			m.player.Pause()
		}
		return
	}
	if m.player == nil {
		buf, err := s.Soundtrack()
		m.err = err
		if err != nil || len(buf) == 0 {
			return
		}
		m.player = audio.Context.NewPlayerF32FromBytes(buf)
		m.player.SetBufferSize(30 * time.Millisecond)
		m.player.SetVolume(.55)
	}
	m.player.Pause()
	m.err = m.player.SetPosition(time.Duration(tick) * time.Second / 60)
	if m.err == nil {
		m.player.Play()
	}
}
