package music

import (
	"bytes"
	"encoding/binary"
	"io"
	"log"
	"math"
	"sync"
	"time"

	audiolib "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/kazzmir/master-of-magic/game/magic/audio"
)

const (
	stereoBytes  = 8
	bytesPerTick = audio.SampleRate * stereoBytes / 60
)

// CuePlayer keeps a short, synthesized score on one output stream. A skip
// blends into the destination without pausing, flushing queued sound or
// starting a second synth with missing sustained notes.
type CuePlayer struct {
	*audiolib.Player
	source *cueStream
}

func NewCuePlayer(pcm []byte) (*CuePlayer, error) {
	source := newCueStream(pcm)
	player, err := audio.Context.NewPlayerF32(source)
	if err != nil {
		return nil, err
	}
	player.SetBufferSize(30 * time.Millisecond)
	return &CuePlayer{Player: player, source: source}, nil
}

// SkipTo crossfades the next available samples into the last few frames
// before the requested beat. Already in the transition? Let it finish.
func (p *CuePlayer) SkipTo(beat, frames int) {
	if p != nil {
		p.source.skipTo(beat, frames)
	}
}

// NextFrame follows what reached the speaker, not how far the decoder read
// ahead. The visual clock also works with music off or no audio device.
func (p *CuePlayer) NextFrame(current int) int {
	if p == nil || !audio.IsReady() || !p.IsPlaying() {
		return current + 1
	}
	return p.source.nextFrame(current, p.Position())
}

type cueStream struct {
	mu      sync.Mutex
	pcm     []byte
	track   *bytes.Reader
	blend   []byte
	advance time.Duration
	stalled int
}

func newCueStream(pcm []byte) *cueStream {
	return &cueStream{pcm: pcm, track: bytes.NewReader(pcm)}
}

func (s *cueStream) nextFrame(current int, played time.Duration) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	frame := int(((played+s.advance)*60 + time.Second/2) / time.Second)
	// Allow brief repeats when the mixer updates in blocks. Never rewind
	// a scene or undo a manual page advance to wait for the soundtrack.
	if frame <= current {
		s.stalled++
	} else {
		s.stalled = 0
	}
	if frame == 0 || frame < current-6 || s.stalled > 6 {
		return current + 1
	}
	return max(current, frame)
}

func (s *cueStream) Read(dst []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, err := s.track.Read(dst)
	if len(s.blend) > 0 {
		m := copy(dst[:n], s.blend)
		s.blend = s.blend[m:]
	}
	return n, err
}

// Explicit seeks (scrubbing, replay, loop) always address the original cue.
func (s *cueStream) Seek(offset int64, whence int) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pos, err := s.track.Seek(offset, whence)
	if err == nil {
		s.blend = nil
		s.advance = 0
		s.stalled = 0
	}
	return pos, err
}

func (s *cueStream) skipTo(beat, frames int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if frames < 1 || beat <= frames || beat > len(s.pcm)/bytesPerTick || s.advance != 0 {
		return
	}
	cursor := len(s.pcm) - s.track.Len()
	// Keep a partly read stereo pair intact, even with an odd buffer size.
	start := (cursor + stereoBytes - 1) / stereoBytes * stereoBytes
	dest := (beat - frames) * bytesPerTick
	if start >= dest {
		return
	}
	size := bytesPerTick * frames
	s.blend = make([]byte, start-cursor+size)
	copy(s.blend, s.pcm[cursor:start])
	crossfade(s.blend[start-cursor:], s.pcm[start:start+size], s.pcm[dest:dest+size])
	// Position() still counts samples of output, including those already
	// in the audio buffer. Only the unplayed portion moves forward.
	dropped := int64(dest - start)
	s.track.Seek(dropped, io.SeekCurrent)
	s.advance = time.Duration(dropped) * time.Second / (stereoBytes * audio.SampleRate)
}

// Equal-power gains with zero slope at both ends. Use identical weights
// for the two channels and the same linked limiter as live synthesis.
func crossfade(out, from, to []byte) {
	copy(out[:stereoBytes], from)
	copy(out[len(out)-stereoBytes:], to[len(out)-stereoBytes:])
	for i := stereoBytes; i < len(out)-stereoBytes; i += stereoBytes {
		x := float64(i) / float64(len(out)-stereoBytes)
		b, a := math.Sincos(x * x * (3 - 2*x) * math.Pi / 2)
		mix := func(k int) float32 {
			u := math.Float32frombits(binary.LittleEndian.Uint32(from[k:]))
			v := math.Float32frombits(binary.LittleEndian.Uint32(to[k:]))
			return float32(a)*u + float32(b)*v
		}
		l, r := limitStereo(mix(i), mix(i+4))
		binary.LittleEndian.PutUint32(out[i:], math.Float32bits(l))
		binary.LittleEndian.PutUint32(out[i+4:], math.Float32bits(r))
	}
}

// PushDiscovery has the same queue lifetime as PushSong. Only the HD
// discovery film needs a seekable version of this song. Ordinary spells
// that happen to use the same music keep their normal streaming player.
func (m *Music) PushDiscovery() *CuePlayer {
	m.songQueue = append(m.songQueue, Songs{Songs: []Song{SongLearnSpell}})
	if !m.Enabled || audio.Context == nil {
		return nil
	}
	// Render once per game, before stopping the preceding background song.
	if m.discoveryPCM == nil {
		buf, err := m.RenderCue(SongLearnSpell, 0)
		if err != nil {
			log.Printf("Unable to render discovery cue: %v", err)
			m.PlaySong(SongLearnSpell)
			return nil
		}
		m.discoveryPCM = buf
	}
	m.Stop()
	cue, err := NewCuePlayer(m.discoveryPCM)
	if err != nil {
		log.Printf("Unable to open discovery cue: %v", err)
		m.PlaySong(SongLearnSpell)
		return nil
	}
	m.volumeMutex.Lock()
	defer m.volumeMutex.Unlock()
	m.cue = cue
	cue.SetVolume(m.volume)
	cue.Play()
	return cue
}
